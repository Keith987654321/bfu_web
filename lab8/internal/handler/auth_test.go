package handler

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"miniserver/lab8/internal/user"
)

func TestAuthentication(t *testing.T) {
	api := newTestHandler(t)
	created := request(api, "POST", "/users", `{"name":"Ada","age":24,"password":"lab-password"}`)
	if created.Code != http.StatusCreated || strings.Contains(created.Body.String(), "password") {
		t.Fatalf("register = %d %s", created.Code, created.Body)
	}
	path := created.Header().Get("Location")
	checkJSONError(t, request(api, "POST", "/auth/login", `{"name":"Ada","password":"wrong-password"}`), http.StatusUnauthorized)
	checkJSONError(t, request(api, "POST", "/auth/login", `{"name":"Nobody","password":"lab-password"}`), http.StatusUnauthorized)
	missing := request(api, "GET", "/users/me", "")
	checkJSONError(t, missing, http.StatusUnauthorized)
	if missing.Header().Get("WWW-Authenticate") != "Bearer" {
		t.Fatalf("missing Bearer challenge: %v", missing.Header())
	}
	checkJSONError(t, requestAs(api, "GET", "/users/me", "", "invalid-jwt"), http.StatusUnauthorized)
	checkJSONError(t, request(api, "DELETE", path, ""), http.StatusUnauthorized)

	token := loginToken(t, api, "Ada", "lab-password")
	profile := requestAs(api, "GET", "/users/me", "", token)
	if profile.Code != http.StatusOK || profile.Body.String() != created.Body.String() {
		t.Fatalf("profile = %d %s", profile.Code, profile.Body)
	}
	if profile.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("profile is cacheable")
	}

	second := request(api, "POST", "/users", `{"name":"Grace","age":30,"password":"lab-password"}`)
	if second.Code != http.StatusCreated {
		t.Fatalf("register second user = %d %s", second.Code, second.Body)
	}
	other := second.Header().Get("Location")
	checkJSONError(t, requestAs(api, "PUT", other, `{"name":"Grace","age":32}`, token), http.StatusForbidden)
	checkJSONError(t, requestAs(api, "PATCH", other, `{"age":32}`, token), http.StatusForbidden)
	checkJSONError(t, requestAs(api, "DELETE", other, "", token), http.StatusForbidden)
	deleted := requestAs(api, "DELETE", path, "", token)
	if deleted.Code != http.StatusNoContent {
		t.Fatalf("delete own account = %d %s", deleted.Code, deleted.Body)
	}
	checkJSONError(t, requestAs(api, "GET", "/users/me", "", token), http.StatusUnauthorized)
}

func loginToken(t *testing.T, api http.Handler, name, password string) string {
	t.Helper()
	body, err := json.Marshal(user.Login{Name: name, Password: password})
	if err != nil {
		t.Fatal(err)
	}
	response := request(api, "POST", "/auth/login", string(body))
	var result struct {
		Token string `json:"token"`
	}
	if response.Code != http.StatusOK || response.Header().Get("Cache-Control") != "no-store" ||
		json.Unmarshal(response.Body.Bytes(), &result) != nil || result.Token == "" {
		t.Fatalf("login = %d %s", response.Code, response.Body)
	}
	return result.Token
}
