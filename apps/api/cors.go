package main

import (
	"net/http"
	"strings"
)

// parseAllowedOrigins はALLOWED_ORIGINS（comma区切り）を読む。
// 例: "http://localhost:3000,https://beatroom.example"
func parseAllowedOrigins(s string) map[string]bool {
	origins := map[string]bool{}
	for o := range strings.SplitSeq(s, ",") {
		o = strings.TrimSpace(o)
		if o != "" {
			origins[o] = true
		}
	}
	return origins
}

// withCORS は、許可したoriginのbrowserからだけAPIを呼べるようにする（ADR 0015）。
// tokenはcookieではなくAuthorization headerで送るので、credentials（cookie）は許可しない。
func withCORS(allowed map[string]bool, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		// 結果がOriginによって変わることをcacheに伝える
		w.Header().Add("Vary", "Origin")

		if origin != "" && allowed[origin] {
			w.Header().Set("Access-Control-Allow-Origin", origin)
		}

		// preflight: browserが本番のrequestの前に「送ってよいか」を確認するrequest
		if r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != "" {
			if !allowed[origin] {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			w.Header().Set("Access-Control-Max-Age", "600")
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
