package main

// 認証middleware。仕様はauth_middleware_test.go

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/wataruhisano/beat-room/apps/api/internal/db"
)

// contextから値を取り出すときの鍵。middleware.goの loggerKey と同じ考え方
type userIDKey struct{}

// contextWithUserID はctxにusers.idを入れた、新しいcontextを返す
func contextWithUserID(ctx context.Context, id uuid.UUID) context.Context {
	return context.WithValue(ctx, userIDKey{}, id)
}

// userIDFrom はctxからusers.idを取り出す。入っていなければok=false
func userIDFrom(ctx context.Context) (uuid.UUID, bool) {
	id, ok := ctx.Value(userIDKey{}).(uuid.UUID)
	return id, ok
}

// ensureUser はFirebase UIDに対応するusers.idを返す。初回loginなら行を作る。
// 0件（pgx.ErrNoRows）以外のerrorはDB障害として、行を作らずにそのまま返す
func ensureUser(ctx context.Context, users userStore, tok verifiedToken) (uuid.UUID, error) {
	id, err := users.GetUserIDByAuthSubject(ctx, tok.Subject)
	if err == nil {
		return id, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, err
	}

	// Googleの表示名が空ならNULLにする（display_nameはnullable、ADR 0011）
	var name *string
	if tok.Name != "" {
		name = &tok.Name
	}
	return users.CreateUser(ctx, db.CreateUserParams{
		AuthSubject: tok.Subject,
		DisplayName: name,
	})
}

// withAuth はID tokenを検証し、users.idをcontextに入れてからnextを呼ぶ。
// tokenがない・不正なら401、DB障害なら500を返し、nextは呼ばない
func withAuth(verifier tokenVerifier, users userStore, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Authorization: Bearer <token> からtokenを取り出す
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || token == "" {
			writeJSON(w, r, http.StatusUnauthorized, statusResponse{Status: "unauthorized"})
			return
		}

		// 署名、aud、iss、expを検証する。tokenそのものは絶対にlogへ出さない
		tok, err := verifier.Verify(r.Context(), token)
		if err != nil {
			loggerFrom(r.Context()).Info("invalid id token", "error", err)
			writeJSON(w, r, http.StatusUnauthorized, statusResponse{Status: "unauthorized"})
			return
		}

		// server側の異常なので、Errorでlogに残す
		id, err := ensureUser(r.Context(), users, tok)
		if err != nil {
			loggerFrom(r.Context()).Error("failed to ensure user", "error", err)
			writeJSON(w, r, http.StatusInternalServerError, statusResponse{Status: "error"})
			return
		}

		r = r.WithContext(contextWithUserID(r.Context(), id))
		next.ServeHTTP(w, r)
	})
}
