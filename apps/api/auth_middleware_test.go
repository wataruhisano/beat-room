package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/wataruhisano/beat-room/apps/api/internal/db"
)

// fakeVerifier は "good-token" だけを本物として扱う偽のFirebase
type fakeVerifier struct {
	token verifiedToken
}

func (f fakeVerifier) Verify(_ context.Context, idToken string) (verifiedToken, error) {
	if idToken != "good-token" {
		return verifiedToken{}, errors.New("invalid token")
	}
	return f.token, nil
}

// fakeUserStore はmemory上のusers table
type fakeUserStore struct {
	ids       map[string]uuid.UUID // auth_subject -> id
	getErr    error                // GetUserIDByAuthSubjectで返すerror（DB障害の再現）
	created   []db.CreateUserParams
	getCalled int
}

func (s *fakeUserStore) GetUserIDByAuthSubject(_ context.Context, authSubject string) (uuid.UUID, error) {
	s.getCalled++
	if s.getErr != nil {
		return uuid.Nil, s.getErr
	}
	id, ok := s.ids[authSubject]
	if !ok {
		return uuid.Nil, pgx.ErrNoRows
	}
	return id, nil
}

func (s *fakeUserStore) CreateUser(_ context.Context, arg db.CreateUserParams) (uuid.UUID, error) {
	s.created = append(s.created, arg)
	id := uuid.New()
	s.ids[arg.AuthSubject] = id
	return id, nil
}

// nextが呼ばれたか、呼ばれたときcontextにどのidが入っていたかを記録する
type recordingHandler struct {
	called bool
	userID uuid.UUID
	hasID  bool
}

func (h *recordingHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.called = true
	h.userID, h.hasID = userIDFrom(r.Context())
	w.WriteHeader(http.StatusOK)
}

func serveWithAuth(t *testing.T, verifier tokenVerifier, store userStore, authHeader string) (*httptest.ResponseRecorder, *recordingHandler) {
	t.Helper()
	next := &recordingHandler{}
	req := httptest.NewRequest(http.MethodGet, "/me", nil)
	if authHeader != "" {
		req.Header.Set("Authorization", authHeader)
	}
	rec := httptest.NewRecorder()
	withAuth(verifier, store, next).ServeHTTP(rec, req)
	return rec, next
}

func TestWithAuthRejectsMissingOrInvalidToken(t *testing.T) {
	tests := []struct {
		name   string
		header string
	}{
		{"no header", ""},
		{"not bearer", "Basic good-token"},
		{"empty token", "Bearer "},
		{"invalid token", "Bearer forged-token"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &fakeUserStore{ids: map[string]uuid.UUID{}}
			rec, next := serveWithAuth(t, fakeVerifier{token: verifiedToken{Subject: "fb_1"}}, store, tt.header)

			if rec.Code != http.StatusUnauthorized {
				t.Errorf("status = %d, want 401", rec.Code)
			}
			if next.called {
				t.Error("next handler was called; request must stop at the middleware")
			}
			if store.getCalled > 0 || len(store.created) > 0 {
				t.Error("users table was touched before the token was verified")
			}
		})
	}
}

func TestWithAuthExistingUser(t *testing.T) {
	existing := uuid.New()
	store := &fakeUserStore{ids: map[string]uuid.UUID{"fb_1": existing}}

	rec, next := serveWithAuth(t, fakeVerifier{token: verifiedToken{Subject: "fb_1", Name: "Wataru"}}, store, "Bearer good-token")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if !next.called || !next.hasID || next.userID != existing {
		t.Errorf("context user id = %v (has=%v), want %v", next.userID, next.hasID, existing)
	}
	if len(store.created) != 0 {
		t.Error("CreateUser was called for an existing user")
	}
}

func TestWithAuthCreatesUserOnFirstLogin(t *testing.T) {
	t.Run("with display name", func(t *testing.T) {
		store := &fakeUserStore{ids: map[string]uuid.UUID{}}

		rec, next := serveWithAuth(t, fakeVerifier{token: verifiedToken{Subject: "fb_new", Name: "Wataru"}}, store, "Bearer good-token")

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		if len(store.created) != 1 {
			t.Fatalf("CreateUser called %d times, want 1", len(store.created))
		}
		got := store.created[0]
		if got.AuthSubject != "fb_new" {
			t.Errorf("AuthSubject = %q, want fb_new", got.AuthSubject)
		}
		if got.DisplayName == nil || *got.DisplayName != "Wataru" {
			t.Errorf("DisplayName = %v, want Wataru", got.DisplayName)
		}
		if !next.hasID || next.userID != store.ids["fb_new"] {
			t.Error("context does not hold the newly created user id")
		}
	})

	t.Run("without display name stores NULL", func(t *testing.T) {
		store := &fakeUserStore{ids: map[string]uuid.UUID{}}

		serveWithAuth(t, fakeVerifier{token: verifiedToken{Subject: "fb_new"}}, store, "Bearer good-token")

		if len(store.created) != 1 || store.created[0].DisplayName != nil {
			t.Errorf("DisplayName = %v, want nil", store.created)
		}
	})
}

func TestWithAuthDatabaseError(t *testing.T) {
	store := &fakeUserStore{ids: map[string]uuid.UUID{}, getErr: errors.New("connection refused")}

	rec, next := serveWithAuth(t, fakeVerifier{token: verifiedToken{Subject: "fb_1"}}, store, "Bearer good-token")

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
	if next.called {
		t.Error("next handler was called after a database error")
	}
	if len(store.created) != 0 {
		t.Error("CreateUser must not be called when the lookup failed for a reason other than no rows")
	}
}

func TestMe(t *testing.T) {
	id := uuid.New()
	store := &fakeUserStore{ids: map[string]uuid.UUID{"fb_1": id}}
	h := withAuth(fakeVerifier{token: verifiedToken{Subject: "fb_1"}}, store, http.HandlerFunc(me))

	req := httptest.NewRequest(http.MethodGet, "/me", nil)
	req.Header.Set("Authorization", "Bearer good-token")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var body meResponse
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.UserID != id.String() {
		t.Errorf("user_id = %q, want %q", body.UserID, id)
	}
}

func TestMeWithoutAuthIsServerError(t *testing.T) {
	rec := httptest.NewRecorder()
	me(rec, httptest.NewRequest(http.MethodGet, "/me", nil))

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500 (withAuth is missing in routing)", rec.Code)
	}
}
