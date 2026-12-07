package main

import (
	"context"
	"fmt"

	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/auth"
	"github.com/google/uuid"

	"github.com/wataruhisano/beat-room/apps/api/internal/db"
)

// verifiedToken は、検証済みID tokenからこのAPIが使う情報だけを取り出したもの。
// Firebase固有の型をこのfileの外へ広げないために、自前の型へ詰め替える（ADR 0004）。
type verifiedToken struct {
	Subject string // Firebase UID。users.auth_subjectに入れる
	Name    string // Googleの表示名。空のことがある
}

// tokenVerifier はID tokenを検証する。testでは偽物に差し替える。
type tokenVerifier interface {
	Verify(ctx context.Context, idToken string) (verifiedToken, error)
}

// userStore はusersを読み書きする。実体はsqlcが生成する*db.Queriesで、
// queries/users.sqlに書いたqueryがそのままmethodになる。
type userStore interface {
	GetUserIDByAuthSubject(ctx context.Context, authSubject string) (uuid.UUID, error)
	CreateUser(ctx context.Context, arg db.CreateUserParams) (uuid.UUID, error)
}

type firebaseVerifier struct {
	client *auth.Client
}

// newFirebaseVerifier はFirebase Admin SDKを初期化する。
// FIREBASE_AUTH_EMULATOR_HOSTが設定されていると、SDKは自動でEmulatorへ接続し、
// Emulatorが発行した署名なしtokenも受け付ける。本番では絶対に設定しない（ADR 0011）。
func newFirebaseVerifier(ctx context.Context, projectID string) (*firebaseVerifier, error) {
	app, err := firebase.NewApp(ctx, &firebase.Config{ProjectID: projectID})
	if err != nil {
		return nil, fmt.Errorf("init firebase app: %w", err)
	}
	client, err := app.Auth(ctx)
	if err != nil {
		return nil, fmt.Errorf("init firebase auth: %w", err)
	}
	return &firebaseVerifier{client: client}, nil
}

// Verify は署名、aud（project）、iss（発行者）、exp（有効期限）を検証する。
func (v *firebaseVerifier) Verify(ctx context.Context, idToken string) (verifiedToken, error) {
	token, err := v.client.VerifyIDToken(ctx, idToken)
	if err != nil {
		return verifiedToken{}, err
	}
	name, _ := token.Claims["name"].(string)
	return verifiedToken{Subject: token.UID, Name: name}, nil
}
