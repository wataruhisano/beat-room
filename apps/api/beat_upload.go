package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/wataruhisano/beat-room/apps/api/internal/db"
)

// uploadLimits はMP3の受け付け条件（ADR 0013）。testでは小さい値にできる
type uploadLimits struct {
	MaxBytes    int
	MinDuration time.Duration
	MaxDuration time.Duration
}

var defaultUploadLimits = uploadLimits{
	MaxBytes:    20 << 20, // 20MiB
	MinDuration: 5 * time.Second,
	MaxDuration: 10 * time.Minute,
}

// checkMP3 はfileの中身を確かめる。問題があれば理由のcodeを返し、なければ ""
//
//	"required"  … fileが送られていない（data が nil）
//	"not_mp3"   … MP3として読めない
//	"too_short" … 5秒未満
//	"too_long"  … 10分を超える
func (l uploadLimits) checkMP3(data []byte) (mp3Info, string) {
	if data == nil {
		return mp3Info{}, "required"
	}

	info, err := parseMP3(data)
	if errors.Is(err, errNotMP3) {
		return mp3Info{}, "not_mp3"
	}
	if info.Duration < l.MinDuration {
		return mp3Info{}, "too_short"
	}
	if info.Duration > l.MaxDuration {
		return mp3Info{}, "too_long"
	}
	return info, ""
}

// beatStorageKey は倉庫でのMP3の名前（ADR 0017）。
// 例: users/1b2c…/beats/7f3a….mp3。利用者のfile名は使わない
func beatStorageKey(owner, beatID uuid.UUID) string {
	return fmt.Sprintf("users/%s/beats/%s.mp3", owner, beatID)
}

// POST /beats（multipart/form-data: file, title, bpm, musical_key）
//
// 順番が大事（ADR 0017）:
//
//	① formを読む（20MBで打ち切る）
//	② titleなどと、MP3の中身を検証する。だめなら400で終わり（倉庫にもDBにも何も残らない）
//	③ 倉庫に保存する
//	④ 保存できてから、DBに行を作る
//	⑤ ④が失敗したら、③で入れたfileを消しておく（消せなくても、Phase 5のcleanupで消える）
func (h beatHandlers) upload(w http.ResponseWriter, r *http.Request) {
	owner, ok := ownerFrom(w, r)
	if !ok {
		return
	}

	// ① formを読む
	form, errs, ok := readUploadForm(w, r, h.limits.MaxBytes)
	if !ok {
		return
	}
	if errs != nil {
		writeJSON(w, r, http.StatusBadRequest, invalidResponse{Status: "invalid", Errors: errs})
		return
	}

	// ② 検証。titleなどの問題とfileの問題を、まとめて1回で返す
	meta, errs := validateUploadMeta(form.Title, form.BPM, form.Key)
	info, fileErr := h.limits.checkMP3(form.File)
	if fileErr != "" {
		if errs == nil {
			errs = fieldErrors{}
		}
		errs["file"] = fileErr
	}
	if errs != nil {
		writeJSON(w, r, http.StatusBadRequest, invalidResponse{Status: "invalid", Errors: errs})
		return
	}

	// ③ 倉庫に保存する
	id := uuid.New()
	key := beatStorageKey(owner, id)
	err := h.files.put(r.Context(), key, form.File, "audio/mpeg")
	if err != nil {
		serverError(w, r, "put beat file", err)
		return
	}
	// ④ DBに行を作る
	beat, err := h.store.create(r.Context(), db.CreateBeatParams{
		ID:               id,
		OwnerUserID:      owner,
		Title:            meta.Title,
		Bpm:              meta.BPM,
		MusicalKey:       meta.MusicalKey,
		DurationMs:       int32(info.Duration.Milliseconds()),
		StorageKey:       key,
		OriginalFilename: cleanFilename(form.Filename),
		ByteSize:         int64(len(form.File)),
	})
	if err != nil {
		// ⑤ どこからも参照されないfileを残さないよう、できるだけ消す
		h.deleteOrphan(r, key)
		serverError(w, r, "create beat", err)
		return
	}

	writeJSON(w, r, http.StatusCreated, toBeatResponse(beat))
}

// deleteOrphan はDBに登録できなかったfileを倉庫から消す。
// requestが切れていても消せるよう、切断の影響を受けない新しいcontextを使う。
// 消せなくても利用者には見えないので、logに残すだけにする
func (h beatHandlers) deleteOrphan(r *http.Request, key string) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 10*time.Second)
	defer cancel()
	if err := h.files.delete(ctx, key); err != nil {
		loggerFrom(r.Context()).Error("delete orphan beat file", "key", key, "error", err)
	}
}
