package handler

import (
	"net/http"
	"testing"
)

func TestPatchProfile(t *testing.T) {
	api := newTestHandler(t)
	created := request(api, "POST", "/users", `{"name":"Ada","age":24,"password":"lab-password"}`)
	path := created.Header().Get("Location")
	if created.Code != http.StatusCreated || path == "" {
		t.Fatalf("register = %d %s", created.Code, created.Body)
	}
	token := loginToken(t, api, "Ada", "lab-password")
	checkJSONError(t, request(api, "PATCH", path, `{"age":32}`), http.StatusUnauthorized)
	for _, body := range []string{`{}`, `{"age":151}`, `{"name":"  "}`, `{"id":2}`} {
		checkJSONError(t, requestAs(api, "PATCH", path, body, token), http.StatusBadRequest)
	}
	patched := requestAs(api, "PATCH", path, `{"age":32}`, token)
	if patched.Code != http.StatusOK || patched.Body.String() != "{\"id\":1,\"name\":\"Ada\",\"age\":32}\n" {
		t.Fatalf("patch = %d %s", patched.Code, patched.Body)
	}
}

func TestListOptions(t *testing.T) {
	api := newTestHandler(t)
	for _, query := range []string{
		"min_age=", "min_age=151", "min_age=20&min_age=20", "include_event_count=yes", "include_event_count=%",
	} {
		checkJSONError(t, request(api, "GET", "/users?"+query, ""), http.StatusBadRequest)
	}
	response := request(api, "GET", "/users?min_age=1&include_event_count=false", "")
	if response.Code != http.StatusOK || response.Body.String() != "[]\n" {
		t.Fatalf("list = %d %s", response.Code, response.Body)
	}
}
