package main

import "net/http"

type meResponse struct {
	UserID string `json:"user_id"`
}

// GET /me: loginしている本人のusers.idを返す。withAuthの内側でだけ使う
func me(w http.ResponseWriter, r *http.Request) {
	id, ok := userIDFrom(r.Context())
	if !ok {
		// withAuthを付け忘れた配線のbug。空のidで処理を続けず、止める
		loggerFrom(r.Context()).Error("user id not found in context")
		writeJSON(w, r, http.StatusInternalServerError, statusResponse{Status: "error"})
		return
	}
	writeJSON(w, r, http.StatusOK, meResponse{UserID: id.String()})
}
