package main

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

func TestWithCORS(t *testing.T) {
	allowed := parseAllowedOrigins(" http://localhost:3000 , https://beatroom.example,")
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	h := withCORS(allowed, next)

	tests := []struct {
		name       string
		method     string
		origin     string
		preflight  bool
		wantStatus int
		wantAllow  string
	}{
		{"allowed origin", http.MethodGet, "http://localhost:3000", false, http.StatusOK, "http://localhost:3000"},
		{"second allowed origin", http.MethodGet, "https://beatroom.example", false, http.StatusOK, "https://beatroom.example"},
		{"unknown origin gets no allow header", http.MethodGet, "https://evil.example", false, http.StatusOK, ""},
		{"no origin (curl, server)", http.MethodGet, "", false, http.StatusOK, ""},
		{"preflight from allowed origin", http.MethodOptions, "http://localhost:3000", true, http.StatusNoContent, "http://localhost:3000"},
		{"preflight from unknown origin", http.MethodOptions, "https://evil.example", true, http.StatusForbidden, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, "/me", nil)
			if tt.origin != "" {
				req.Header.Set("Origin", tt.origin)
			}
			if tt.preflight {
				req.Header.Set("Access-Control-Request-Method", "GET")
			}
			rec := httptest.NewRecorder()

			h.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if got := rec.Header().Get("Access-Control-Allow-Origin"); got != tt.wantAllow {
				t.Errorf("Access-Control-Allow-Origin = %q, want %q", got, tt.wantAllow)
			}
			if got := rec.Header().Get("Vary"); got != "Origin" {
				t.Errorf("Vary = %q, want Origin", got)
			}
		})
	}
}

// APIが使うmethodはすべてpreflightで許可されていること。
// 抜けるとbrowserだけが「Failed to fetch」になり、curlやGoのtestでは気づけない
func TestWithCORSAllowsAPIMethods(t *testing.T) {
	h := withCORS(parseAllowedOrigins("http://localhost:3000"), http.NotFoundHandler())

	req := httptest.NewRequest(http.MethodOptions, "/artists/x", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	req.Header.Set("Access-Control-Request-Method", http.MethodPut)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	allowed := strings.Split(rec.Header().Get("Access-Control-Allow-Methods"), ", ")
	for _, m := range []string{http.MethodGet, http.MethodPost, http.MethodPut} {
		if !slices.Contains(allowed, m) {
			t.Errorf("Access-Control-Allow-Methods = %v, missing %s", allowed, m)
		}
	}
}
