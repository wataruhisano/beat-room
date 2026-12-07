package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/wataruhisano/beat-room/apps/api/internal/db"
)

func healthz(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, r, http.StatusOK, statusResponse{Status: "ok"})
}

type pinger interface {
	Ping(ctx context.Context) error
}

func readyz(db pinger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		if err := db.Ping(ctx); err != nil {
			loggerFrom(r.Context()).Error("ping database", "error", err)
			writeJSON(w, r, http.StatusServiceUnavailable, statusResponse{Status: "unavailable"})
			return
		}

		writeJSON(w, r, http.StatusOK, statusResponse{Status: "ok"})
	}
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		logger.Error("DATABASE_URL is required")
		os.Exit(1)
	}

	projectID := os.Getenv("FIREBASE_PROJECT_ID")
	if projectID == "" {
		logger.Error("FIREBASE_PROJECT_ID is required")
		os.Exit(1)
	}

	allowedOrigins := parseAllowedOrigins(os.Getenv("ALLOWED_ORIGINS"))
	if len(allowedOrigins) == 0 {
		logger.Error("ALLOWED_ORIGINS is required")
		os.Exit(1)
	}

	if host := os.Getenv("FIREBASE_AUTH_EMULATOR_HOST"); host != "" {
		// 本番で設定されていたら気づけるように、起動時に必ず警告する（ADR 0011）
		logger.Warn("using Firebase Auth Emulator; unsigned tokens are accepted", "host", host)
	}

	pool, err := pgxpool.New(context.Background(), databaseURL)
	if err != nil {
		logger.Error("create database pool", "error", err)
		os.Exit(1)
	}

	verifier, err := newFirebaseVerifier(context.Background(), projectID)
	if err != nil {
		logger.Error("create token verifier", "error", err)
		os.Exit(1)
	}
	queries := db.New(pool)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", healthz)
	mux.HandleFunc("GET /readyz", readyz(pool))

	// 認証が必要なroute。withAuthで包んだhandlerだけがuserIDFromを使える
	mux.Handle("GET /me", withAuth(verifier, queries, http.HandlerFunc(me)))

	handler := withRequestLogging(logger, withRecovery(withCORS(allowedOrigins, mux)))

	logger.Info("listening", "port", port)
	if err := http.ListenAndServe(":"+port, handler); err != nil {
		logger.Error("server stopped", "error", err)
		os.Exit(1)
	}
}
