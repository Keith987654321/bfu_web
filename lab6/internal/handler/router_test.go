package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"miniserver/lab6/internal/user"
)

func TestHome(t *testing.T) {
	response := httptest.NewRecorder()
	newTestHandler(t).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/", nil))
	if response.Code != http.StatusOK || response.Body.String() != "Main Page\n" {
		t.Fatalf("GET / returned %d and %q", response.Code, response.Body)
	}
	if got := response.Header().Get("Content-Type"); got != "text/plain; charset=utf-8" {
		t.Fatalf("unexpected Content-Type: %q", got)
	}
}

func TestUserLifecycle(t *testing.T) {
	api := newTestHandler(t)
	if list := request(api, "GET", "/users", ""); list.Code != 200 || list.Body.String() != "[]\n" {
		t.Fatalf("unexpected empty list: %d %q", list.Code, list.Body)
	}
	created := request(api, "POST", "/users", `{"name":"Ada","age":25,"password":"lab-password"}`)
	if created.Code != 201 || created.Header().Get("Location") != "/users/1" {
		t.Fatalf("create returned %d, Location %q, body %s", created.Code, created.Header().Get("Location"), created.Body)
	}
	path := created.Header().Get("Location")
	token := loginToken(t, api, "Ada", "lab-password")

	for _, step := range []struct {
		method, path, body string
		status             int
		age                int
	}{
		{"GET", path, "", 200, 25},
		{"PUT", path, `{"name":"Ada","age":29}`, 200, 29},
		{"PUT", path, `{"name":"Ada","age":29}`, 200, 29},
		{"GET", path, "", 200, 29},
		{"DELETE", path, "", 204, 0},
		{"GET", path, "", 404, 0},
	} {
		got := requestAs(api, step.method, step.path, step.body, token)
		if got.Code != step.status {
			t.Fatalf("%s %s returned %d %q, want %d", step.method, step.path, got.Code, got.Body, step.status)
		}
		if step.age != 0 {
			var record user.User
			if err := json.Unmarshal(got.Body.Bytes(), &record); err != nil || record.ID != 1 || record.Name != "Ada" || record.Age != step.age {
				t.Fatalf("unexpected user: %+v (%v)", record, err)
			}
		}
		if step.status == 204 && got.Body.Len() != 0 {
			t.Fatal("204 should have an empty body")
		}
	}

	spec := request(api, "GET", "/openapi.json", "")
	if spec.Code != 200 || !bytes.Equal(spec.Body.Bytes(), apiSpec) || !json.Valid(spec.Body.Bytes()) {
		t.Fatal("invalid OpenAPI response")
	}
}

func request(handler http.Handler, method, path, body string) *httptest.ResponseRecorder {
	return requestAs(handler, method, path, body, "")
}

func requestAs(handler http.Handler, method, path, body, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	return res
}
