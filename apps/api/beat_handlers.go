package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/wataruhisano/beat-room/apps/api/internal/db"
)

// maxBeatMetaBody はBeatのmetadata編集（JSON）のrequest bodyの上限
const maxBeatMetaBody = 16 << 10 // 16KiB

type beatHandlers struct {
	store  *beatStore
	files  objectStore
	limits uploadLimits
}

// --- responseの形 ---
// storage_keyは内部の値なので返さない

type beatResponse struct {
	ID               string     `json:"id"`
	Title            string     `json:"title"`
	BPM              *int16     `json:"bpm"`
	MusicalKey       *string    `json:"musical_key"`
	DurationMs       int32      `json:"duration_ms"`
	OriginalFilename string     `json:"original_filename"`
	ByteSize         int64      `json:"byte_size"`
	ArchivedAt       *time.Time `json:"archived_at"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

type beatListResponse struct {
	Beats []beatResponse `json:"beats"`
}

func toBeatResponse(b db.Beat) beatResponse {
	return beatResponse{
		ID:               b.ID.String(),
		Title:            b.Title,
		BPM:              b.Bpm,
		MusicalKey:       b.MusicalKey,
		DurationMs:       b.DurationMs,
		OriginalFilename: b.OriginalFilename,
		ByteSize:         b.ByteSize,
		ArchivedAt:       b.ArchivedAt,
		CreatedAt:        b.CreatedAt,
		UpdatedAt:        b.UpdatedAt,
	}
}

// --- handler ---

// GET /beats?archived=true
func (h beatHandlers) list(w http.ResponseWriter, r *http.Request) {
	owner, ok := ownerFrom(w, r)
	if !ok {
		return
	}
	rows, err := h.store.list(r.Context(), owner, r.URL.Query().Get("archived") == "true")
	if err != nil {
		serverError(w, r, "list beats", err)
		return
	}
	res := beatListResponse{Beats: make([]beatResponse, 0, len(rows))}
	for _, b := range rows {
		res.Beats = append(res.Beats, toBeatResponse(b))
	}
	writeJSON(w, r, http.StatusOK, res)
}

// GET /beats/{id}
func (h beatHandlers) get(w http.ResponseWriter, r *http.Request) {
	h.withBeat(w, r, "get beat", h.store.get)
}

// POST /beats/{id}/archive
func (h beatHandlers) archive(w http.ResponseWriter, r *http.Request) {
	h.withBeat(w, r, "archive beat", h.store.archive)
}

// POST /beats/{id}/restore
func (h beatHandlers) restore(w http.ResponseWriter, r *http.Request) {
	h.withBeat(w, r, "restore beat", h.store.restore)
}

// PUT /beats/{id} はtitleとmetadataだけを変える（JSON）。MP3の差し替えはしない
func (h beatHandlers) update(w http.ResponseWriter, r *http.Request) {
	var in beatMetaInput
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBeatMetaBody)).Decode(&in); err != nil {
		writeJSON(w, r, http.StatusBadRequest, invalidResponse{Status: "invalid_json"})
		return
	}
	meta, errs := validateBeatMeta(in)
	if errs != nil {
		writeJSON(w, r, http.StatusBadRequest, invalidResponse{Status: "invalid", Errors: errs})
		return
	}
	h.withBeat(w, r, "update beat", func(ctx context.Context, owner, id uuid.UUID) (db.Beat, error) {
		return h.store.update(ctx, owner, id, meta)
	})
}

// withBeat は「URLのidのBeatに1つ操作をして、結果を返す」handlerの共通部分
func (h beatHandlers) withBeat(
	w http.ResponseWriter, r *http.Request, action string,
	op func(ctx context.Context, owner, id uuid.UUID) (db.Beat, error),
) {
	owner, ok := ownerFrom(w, r)
	if !ok {
		return
	}
	id, ok := artistIDFrom(w, r) // URLの{id}をUUIDとして読む。Artistと同じ処理
	if !ok {
		return
	}
	b, err := op(r.Context(), owner, id)
	if errors.Is(err, errNotFound) {
		notFound(w, r)
		return
	}
	if err != nil {
		serverError(w, r, action, err)
		return
	}
	writeJSON(w, r, http.StatusOK, toBeatResponse(b))
}

// --- uploadのformを読む ---

// uploadForm はmultipart/form-dataから読んだ内容
type uploadForm struct {
	File     []byte // MP3の中身。fileが送られていなければnil
	Filename string // 利用者のPCでのfile名
	Title    string
	BPM      string
	Key      string
}

// maxFormField はtitleなどの文字の欄1つあたりの上限
const maxFormField = 4 << 10 // 4KiB

// readUploadForm はmultipart/form-dataを先頭から順に読む。
// fileは maxBytes までしか読まず、それを超えたら too_large にする（ADR 0013）。
// formとして読めなければ400を返して ok=false
func readUploadForm(w http.ResponseWriter, r *http.Request, maxBytes int) (form uploadForm, errs fieldErrors, ok bool) {
	// body全体の上限。file + 文字の欄 + 区切りの余裕
	r.Body = http.MaxBytesReader(w, r.Body, int64(maxBytes)+64<<10)

	mr, err := r.MultipartReader()
	if err != nil {
		writeJSON(w, r, http.StatusBadRequest, invalidResponse{Status: "invalid_form"})
		return uploadForm{}, nil, false
	}

	for {
		part, err := mr.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return formReadError(w, r, err)
		}

		switch part.FormName() {
		case "file":
			// 上限 + 1byteまで読む。読めた量が上限を超えていれば、大きすぎる
			data, err := io.ReadAll(io.LimitReader(part, int64(maxBytes)+1))
			if err != nil {
				return formReadError(w, r, err)
			}
			if len(data) > maxBytes {
				return uploadForm{}, fieldErrors{"file": "too_large"}, true
			}
			form.File = data
			form.Filename = part.FileName()
		case "title", "bpm", "musical_key":
			b, err := io.ReadAll(io.LimitReader(part, maxFormField))
			if err != nil {
				return formReadError(w, r, err)
			}
			switch part.FormName() {
			case "title":
				form.Title = string(b)
			case "bpm":
				form.BPM = string(b)
			case "musical_key":
				form.Key = string(b)
			}
		}
		// 知らない欄は読み飛ばす（NextPartが残りを捨てる）
	}
	return form, nil, true
}

// formReadError はformを読む途中の失敗を返す。body全体が大きすぎたときは too_large
func formReadError(w http.ResponseWriter, r *http.Request, err error) (uploadForm, fieldErrors, bool) {
	var tooBig *http.MaxBytesError
	if errors.As(err, &tooBig) {
		return uploadForm{}, fieldErrors{"file": "too_large"}, true
	}
	writeJSON(w, r, http.StatusBadRequest, invalidResponse{Status: "invalid_form"})
	return uploadForm{}, nil, false
}
