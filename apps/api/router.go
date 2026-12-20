package main

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/wataruhisano/beat-room/apps/api/internal/db"
)

// newRouter はURLと処理の対応表を作る。main.goと、本物のDBを使うtestの両方から使う
func newRouter(pool *pgxpool.Pool, verifier tokenVerifier) http.Handler {
	queries := db.New(pool)
	artists := artistHandlers{store: newArtistStore(pool)}

	// auth は、loginが必要なrouteを withAuth で包む
	auth := func(h http.HandlerFunc) http.Handler {
		return withAuth(verifier, queries, h)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", healthz)
	mux.HandleFunc("GET /readyz", readyz(pool))

	// ここから下は、すべてloginが必要。handlerはuserIDFromで「誰として」を得る
	mux.Handle("GET /me", auth(me))

	mux.Handle("GET /artists", auth(artists.list))
	mux.Handle("POST /artists", auth(artists.create))
	mux.Handle("GET /artists/{id}", auth(artists.get))
	mux.Handle("PUT /artists/{id}", auth(artists.update))
	mux.Handle("POST /artists/{id}/archive", auth(artists.archive))
	mux.Handle("POST /artists/{id}/restore", auth(artists.restore))

	return mux
}
