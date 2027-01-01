package main

import (
	"bytes"
	"context"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/wataruhisano/beat-room/apps/api/internal/db"
)

// 本物のDBを使うtest。TEST_DATABASE_URLがなければskipする（testdb_test.go）。
// 倉庫は偽物（memoryStore）を使う。本物の倉庫とのやりとりは storage_test.go で確かめる

// validMP3 は約5.2秒のMP3（128kbps、44100Hzのframeを200個）
func validMP3() []byte { return repeatFrames(frame128k(), 200) }

// uploadForm は multipart/form-data のbodyを作る。fileがnilならfileの欄を付けない
type uploadFields struct {
	file     []byte
	filename string
	title    string
	bpm      string
	key      string
}

func (f uploadFields) encode(t *testing.T) (body *bytes.Buffer, contentType string) {
	t.Helper()
	body = &bytes.Buffer{}
	mw := multipart.NewWriter(body)
	for name, value := range map[string]string{"title": f.title, "bpm": f.bpm, "musical_key": f.key} {
		if err := mw.WriteField(name, value); err != nil {
			t.Fatal(err)
		}
	}
	if f.file != nil {
		fw, err := mw.CreateFormFile("file", f.filename)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := fw.Write(f.file); err != nil {
			t.Fatal(err)
		}
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	return body, mw.FormDataContentType()
}

// upload はtokenのuserとして POST /beats を送る
func (a *testAPI) upload(token string, f uploadFields) testResponse {
	a.t.Helper()
	body, contentType := f.encode(a.t)
	req := httptest.NewRequest(http.MethodPost, "/beats", body)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", contentType)
	rec := httptest.NewRecorder()
	a.handler.ServeHTTP(rec, req)
	return testResponse{Status: rec.Code, Body: rec.Body.Bytes()}
}

func nightDrive() uploadFields {
	return uploadFields{file: validMP3(), filename: "Night Drive v2.mp3", title: " Night Drive ", bpm: "140", key: "F#m"}
}

func uploadBeat(t *testing.T, api *testAPI, token string, f uploadFields) beatResponse {
	t.Helper()
	res := api.upload(token, f)
	if res.Status != http.StatusCreated {
		t.Fatalf("upload: status = %d, body = %s", res.Status, res.Body)
	}
	var b beatResponse
	res.decode(t, &b)
	return b
}

func listBeats(t *testing.T, api *testAPI, token, query string) []beatResponse {
	t.Helper()
	res := api.do(token, http.MethodGet, "/beats"+query, nil)
	if res.Status != http.StatusOK {
		t.Fatalf("list: status = %d, body = %s", res.Status, res.Body)
	}
	var l beatListResponse
	res.decode(t, &l)
	return l.Beats
}

func TestUploadBeat(t *testing.T) {
	api := newTestAPI(t)
	token := api.newUser()

	b := uploadBeat(t, api, token, nightDrive())

	if b.Title != "Night Drive" || *b.BPM != 140 || *b.MusicalKey != "F#m" {
		t.Errorf("metadata = %+v", b)
	}
	if b.OriginalFilename != "Night Drive v2.mp3" || b.ByteSize != int64(len(validMP3())) {
		t.Errorf("file info = %+v", b)
	}
	want := (200 * 1152 * time.Second / 44100).Milliseconds()
	if int64(b.DurationMs) != want {
		t.Errorf("duration_ms = %d, want %d", b.DurationMs, want)
	}

	// 倉庫には users/{owner}/beats/{beat_id}.mp3 の名前で、送った中身がそのまま入る
	keys := api.files.keys()
	if len(keys) != 1 || !strings.HasPrefix(keys[0], "users/") || !strings.HasSuffix(keys[0], "/beats/"+b.ID+".mp3") {
		t.Fatalf("stored keys = %v", keys)
	}
	stored, _ := api.files.get(context.Background(), keys[0])
	if !bytes.Equal(stored, validMP3()) {
		t.Error("stored file differs from uploaded file")
	}

	// 取得と一覧
	res := api.do(token, http.MethodGet, "/beats/"+b.ID, nil)
	if res.Status != http.StatusOK {
		t.Fatalf("get: status = %d", res.Status)
	}
	if got := listBeats(t, api, token, ""); len(got) != 1 || got[0].ID != b.ID {
		t.Errorf("list = %+v", got)
	}
}

func TestUploadBeatOptionalMetadata(t *testing.T) {
	api := newTestAPI(t)
	token := api.newUser()

	b := uploadBeat(t, api, token, uploadFields{file: validMP3(), filename: "a.mp3", title: "Untitled"})

	if b.BPM != nil || b.MusicalKey != nil {
		t.Errorf("bpm = %v, key = %v, want both null", b.BPM, b.MusicalKey)
	}
}

func TestUploadBeatValidation(t *testing.T) {
	api := newTestAPI(t)
	token := api.newUser()
	short := repeatFrames(frame128k(), 10) // 約0.26秒

	tests := []struct {
		name   string
		fields uploadFields
		want   fieldErrors
	}{
		{"no file", uploadFields{title: "x"}, fieldErrors{"file": "required"}},
		{"not mp3", uploadFields{file: []byte("hello"), filename: "a.mp3", title: "x"}, fieldErrors{"file": "not_mp3"}},
		{"too short", uploadFields{file: short, filename: "a.mp3", title: "x"}, fieldErrors{"file": "too_short"}},
		{
			"metadata and file together",
			uploadFields{file: []byte("hello"), filename: "a.mp3", title: "  ", bpm: "fast", key: "Gb"},
			fieldErrors{"title": "required", "bpm": "invalid", "musical_key": "invalid", "file": "not_mp3"},
		},
		{"bpm out of range", uploadFields{file: validMP3(), filename: "a.mp3", title: "x", bpm: "300"}, fieldErrors{"bpm": "invalid"}},
		{"title too long", uploadFields{file: validMP3(), filename: "a.mp3", title: strings.Repeat("あ", 201)}, fieldErrors{"title": "too_long"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := api.upload(token, tt.fields)
			if res.Status != http.StatusBadRequest {
				t.Fatalf("status = %d, body = %s", res.Status, res.Body)
			}
			var got invalidResponse
			res.decode(t, &got)
			if len(got.Errors) != len(tt.want) {
				t.Fatalf("errors = %v, want %v", got.Errors, tt.want)
			}
			for k, v := range tt.want {
				if got.Errors[k] != v {
					t.Errorf("errors[%s] = %q, want %q", k, got.Errors[k], v)
				}
			}
		})
	}

	// だめなuploadは、倉庫にもDBにも何も残さない
	if keys := api.files.keys(); len(keys) != 0 {
		t.Errorf("stored keys = %v, want none", keys)
	}
	if got := listBeats(t, api, token, ""); len(got) != 0 {
		t.Errorf("list = %+v, want empty", got)
	}
}

func TestUploadBeatNotMultipart(t *testing.T) {
	api := newTestAPI(t)
	token := api.newUser()

	res := api.do(token, http.MethodPost, "/beats", map[string]string{"title": "x"})

	if res.Status != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", res.Status)
	}
}

func TestBeatIsolationBetweenUsers(t *testing.T) {
	api := newTestAPI(t)
	alice := api.newUser()
	bob := api.newUser()
	b := uploadBeat(t, api, alice, nightDrive())

	// Bobには、AliceのBeatは「存在しない」のと同じに見える
	for _, req := range []struct{ method, path string }{
		{http.MethodGet, "/beats/" + b.ID},
		{http.MethodPut, "/beats/" + b.ID},
		{http.MethodPost, "/beats/" + b.ID + "/archive"},
		{http.MethodPost, "/beats/" + b.ID + "/restore"},
	} {
		res := api.do(bob, req.method, req.path, map[string]any{"title": "stolen"})
		if res.Status != http.StatusNotFound {
			t.Errorf("%s %s: status = %d, want 404", req.method, req.path, res.Status)
		}
	}
	if got := listBeats(t, api, bob, ""); len(got) != 0 {
		t.Errorf("bob's list = %+v, want empty", got)
	}

	// Aliceの側は何も変わっていない
	res := api.do(alice, http.MethodGet, "/beats/"+b.ID, nil)
	var got beatResponse
	res.decode(t, &got)
	if got.Title != "Night Drive" || got.ArchivedAt != nil {
		t.Errorf("alice's beat changed: %+v", got)
	}
}

func TestUpdateArchiveRestoreBeat(t *testing.T) {
	api := newTestAPI(t)
	token := api.newUser()
	b := uploadBeat(t, api, token, nightDrive())

	res := api.do(token, http.MethodPut, "/beats/"+b.ID, map[string]any{"title": "Night Drive (final)", "bpm": nil, "musical_key": "Am"})
	if res.Status != http.StatusOK {
		t.Fatalf("update: status = %d, body = %s", res.Status, res.Body)
	}
	var updated beatResponse
	res.decode(t, &updated)
	if updated.Title != "Night Drive (final)" || updated.BPM != nil || *updated.MusicalKey != "Am" {
		t.Errorf("updated = %+v", updated)
	}
	if updated.DurationMs != b.DurationMs || updated.OriginalFilename != b.OriginalFilename {
		t.Error("update must not change file info")
	}

	res = api.do(token, http.MethodPut, "/beats/"+b.ID, map[string]any{"title": ""})
	if res.Status != http.StatusBadRequest {
		t.Errorf("update with empty title: status = %d, want 400", res.Status)
	}

	if res := api.do(token, http.MethodPost, "/beats/"+b.ID+"/archive", nil); res.Status != http.StatusOK {
		t.Fatalf("archive: status = %d", res.Status)
	}
	if got := listBeats(t, api, token, ""); len(got) != 0 {
		t.Errorf("active list after archive = %+v", got)
	}
	if got := listBeats(t, api, token, "?archived=true"); len(got) != 1 {
		t.Errorf("archived list = %+v", got)
	}

	if res := api.do(token, http.MethodPost, "/beats/"+b.ID+"/restore", nil); res.Status != http.StatusOK {
		t.Fatalf("restore: status = %d", res.Status)
	}
	if got := listBeats(t, api, token, ""); len(got) != 1 {
		t.Errorf("active list after restore = %+v", got)
	}
}

func TestUploadBeatStorageFailure(t *testing.T) {
	api := newTestAPI(t)
	token := api.newUser()
	api.files.failPut = true

	res := api.upload(token, nightDrive())

	if res.Status != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", res.Status)
	}
	// 倉庫に保存できなければ、DBにも行を作らない
	if got := listBeats(t, api, token, ""); len(got) != 0 {
		t.Errorf("list = %+v, want empty", got)
	}
}

// DBへの登録に失敗したら、倉庫に入れたfileを消す。
// DBの失敗は、閉じたpoolを渡して再現する
func TestUploadBeatDatabaseFailureDeletesFile(t *testing.T) {
	pool := testPool(t)
	owner := createTestUser(t, pool)

	closed, err := pgxpool.New(context.Background(), pool.Config().ConnString())
	if err != nil {
		t.Fatal(err)
	}
	closed.Close()

	files := newMemoryStore()
	h := beatHandlers{store: newBeatStore(closed), files: files, limits: defaultUploadLimits}

	body, contentType := nightDrive().encode(t)
	req := httptest.NewRequest(http.MethodPost, "/beats", body)
	req.Header.Set("Content-Type", contentType)
	req = req.WithContext(contextWithUserID(req.Context(), owner))
	rec := httptest.NewRecorder()

	h.upload(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
	if keys := files.keys(); len(keys) != 0 {
		t.Errorf("orphan files = %v, want none", keys)
	}
}

func TestUploadBeatTooLarge(t *testing.T) {
	pool := testPool(t)
	owner := createTestUser(t, pool)
	files := newMemoryStore()
	limits := defaultUploadLimits
	limits.MaxBytes = len(validMP3()) - 1
	h := beatHandlers{store: newBeatStore(pool), files: files, limits: limits}

	body, contentType := nightDrive().encode(t)
	req := httptest.NewRequest(http.MethodPost, "/beats", body)
	req.Header.Set("Content-Type", contentType)
	req = req.WithContext(contextWithUserID(req.Context(), owner))
	rec := httptest.NewRecorder()

	h.upload(rec, req)

	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), `"too_large"`) {
		t.Errorf("status = %d, body = %s", rec.Code, rec.Body)
	}
	if keys := files.keys(); len(keys) != 0 {
		t.Errorf("stored keys = %v, want none", keys)
	}
}

func TestBeatStorageKey(t *testing.T) {
	owner := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	beat := uuid.MustParse("22222222-2222-2222-2222-222222222222")

	got := beatStorageKey(owner, beat)

	want := "users/11111111-1111-1111-1111-111111111111/beats/22222222-2222-2222-2222-222222222222.mp3"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestCleanFilename(t *testing.T) {
	tests := map[string]string{
		"Night Drive.mp3":         "Night Drive.mp3",
		"C:\\Users\\me\\beat.mp3": "beat.mp3",
		"../../etc/passwd":        "passwd",
		"":                        defaultFilename,
		strings.Repeat("あ", 300):  strings.Repeat("あ", 255),
		"  spaced name.mp3  ":     "spaced name.mp3",
	}
	for in, want := range tests {
		if got := cleanFilename(in); got != want {
			t.Errorf("cleanFilename(%q) = %q, want %q", in, got, want)
		}
	}
}

// createTestUser はusersに1行作り、そのidを返す（beatsのowner_user_idに必要）
func createTestUser(t *testing.T, pool *pgxpool.Pool) uuid.UUID {
	t.Helper()
	id, err := db.New(pool).CreateUser(context.Background(), db.CreateUserParams{AuthSubject: "test-" + uuid.NewString()})
	if err != nil {
		t.Fatal(err)
	}
	return id
}
