package handler

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

func TestCORSPreflight(t *testing.T) {
	const allowed = "http://localhost:5173"
	api := CORS([]string{allowed})(newTestHandler(t))
	for _, tt := range []struct {
		name, origin, method string
		headers              []string
		status               int
	}{
		{"allowed", allowed, "PATCH", []string{"authorization, Content-Type"}, http.StatusNoContent},
		{"origin outside allowlist", "https://elsewhere.test", "PATCH", nil, http.StatusForbidden},
		{"unsupported method", allowed, "TRACE", nil, http.StatusForbidden},
		{"unsupported header", allowed, "PATCH", []string{"Authorization", "X-Other"}, http.StatusForbidden},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodOptions, "/users/1", nil)
			r.Header.Set("Origin", tt.origin)
			r.Header.Set("Access-Control-Request-Method", tt.method)
			for _, header := range tt.headers {
				r.Header.Add("Access-Control-Request-Headers", header)
			}
			response := httptest.NewRecorder()
			api.ServeHTTP(response, r)
			if response.Code != tt.status {
				t.Fatalf("preflight = %d %s", response.Code, response.Body)
			}
			h := response.Header()
			for _, key := range []string{"Origin", "Access-Control-Request-Method", "Access-Control-Request-Headers"} {
				if !slices.Contains(h.Values("Vary"), key) {
					t.Errorf("missing Vary %s: %v", key, h)
				}
			}
			if tt.status == http.StatusNoContent {
				if h.Get("Access-Control-Allow-Origin") != allowed ||
					h.Get("Access-Control-Allow-Headers") != "Authorization, Content-Type" ||
					response.Body.Len() != 0 {
					t.Fatalf("unexpected allowed preflight: %v %s", h, response.Body)
				}
			} else if h.Get("Access-Control-Allow-Origin") != "" {
				t.Fatalf("origin allowed on denied preflight: %v", h)
			}
		})
	}
}

func TestCORSActualRequestStillRequiresToken(t *testing.T) {
	const allowed = "http://localhost:5173"
	api := CORS([]string{allowed})(newTestHandler(t))
	for _, origin := range []string{allowed, "http://localhost:5174", ""} {
		r := httptest.NewRequest(http.MethodGet, "/users/me", nil)
		r.Header.Set("Origin", origin)
		response := httptest.NewRecorder()
		api.ServeHTTP(response, r)
		checkJSONError(t, response, http.StatusUnauthorized)
		want := ""
		if origin == allowed {
			want = origin
		}
		if h := response.Header(); h.Get("Access-Control-Allow-Origin") != want ||
			h.Get("Access-Control-Allow-Credentials") != "" || h.Get("Vary") != "Origin" {
			t.Fatalf("origin %q: unexpected headers %v", origin, h)
		}
	}
}
