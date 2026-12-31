package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// testPool は本物のPostgreSQL（test用のDB）へつなぐ。
// TEST_DATABASE_URLがなければ、そのtestはskipする（DBなしでも go test が動くように）。
// localでは `make check-api`（内部で `make test-db`）が、test用DBの作成とmigrationを行う
func testPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set; skipping database test")
	}
	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

// tokenMapVerifier は、testごとに作ったtokenを「誰か」に対応させる偽のFirebase
type tokenMapVerifier map[string]verifiedToken

func (m tokenMapVerifier) Verify(_ context.Context, idToken string) (verifiedToken, error) {
	tok, ok := m[idToken]
	if !ok {
		return verifiedToken{}, errNotFound
	}
	return tok, nil
}

// testAPI は、本物のrouterと本物のDBに、複数のtest userとしてrequestを送る
type testAPI struct {
	t        *testing.T
	handler  http.Handler
	verifier tokenMapVerifier
	files    *memoryStore // 偽の倉庫。uploadされたMP3がここに入る
}

func newTestAPI(t *testing.T) *testAPI {
	t.Helper()
	verifier := tokenMapVerifier{}
	files := newMemoryStore()
	return &testAPI{t: t, handler: newRouter(testPool(t), verifier, files), verifier: verifier, files: files}
}

// newUser はtest userを1人作り、そのtokenを返す。
// Firebase UIDは毎回ランダムなので、testどうし・実行のたびに別のuserになる
func (a *testAPI) newUser() string {
	token := "token-" + uuid.NewString()
	a.verifier[token] = verifiedToken{Subject: "test-" + uuid.NewString()}
	return token
}

type testResponse struct {
	Status int
	Body   []byte
}

func (r testResponse) decode(t *testing.T, v any) {
	t.Helper()
	if err := json.Unmarshal(r.Body, v); err != nil {
		t.Fatalf("decode %s: %v", r.Body, err)
	}
}

// do はtokenのuserとしてrequestを送る。bodyがnilでなければJSONにして送る
func (a *testAPI) do(token, method, path string, body any) testResponse {
	a.t.Helper()
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			a.t.Fatal(err)
		}
		reader = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	a.handler.ServeHTTP(rec, req)
	return testResponse{Status: rec.Code, Body: rec.Body.Bytes()}
}
