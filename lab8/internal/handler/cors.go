package handler

import (
	"net/http"
	"slices"
	"strings"
)

var corsMethods = []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete}

func CORS(allowedOrigins []string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			headers := w.Header()
			headers.Add("Vary", "Origin")
			origin := r.Header.Get("Origin")
			allowed := origin != "" && slices.Contains(allowedOrigins, origin)

			method := r.Header.Get("Access-Control-Request-Method")
			if r.Method == http.MethodOptions {
				headers.Add("Vary", "Access-Control-Request-Method")
				headers.Add("Vary", "Access-Control-Request-Headers")
			}
			if r.Method == http.MethodOptions && origin != "" && method != "" {
				if !allowed || !slices.Contains(corsMethods, method) ||
					!allowedRequestHeaders(r.Header.Values("Access-Control-Request-Headers")) {
					writeError(w, http.StatusForbidden, "CORS preflight denied")
					return
				}
				headers.Set("Access-Control-Allow-Origin", origin)
				headers.Set("Access-Control-Allow-Methods", strings.Join(corsMethods, ", "))
				headers.Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
				w.WriteHeader(http.StatusNoContent)
				return
			}
			if allowed {
				headers.Set("Access-Control-Allow-Origin", origin)
				headers.Set("Access-Control-Expose-Headers", "Location")
			}
			next.ServeHTTP(w, r)
		})
	}
}

func allowedRequestHeaders(values []string) bool {
	for _, header := range strings.Split(strings.Join(values, ","), ",") {
		switch strings.ToLower(strings.TrimSpace(header)) {
		case "", "authorization", "content-type":
		default:
			return false
		}
	}
	return true
}
