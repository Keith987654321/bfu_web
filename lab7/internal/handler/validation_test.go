package handler

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestValidationAndBusinessRules(t *testing.T) {
	api := newTestHandler(t)
	for _, tc := range []struct {
		name, body string
		status     int
	}{
		{"missing age", `{"name":"Ada"}`, 400},
		{"wrong type", `{"name":"Ada","age":"20"}`, 400},
		{"null", `null`, 400},
		{"extra field", `{"name":"Ada","age":20,"email":"a@example.test"}`, 400},
		{"extra JSON", `{"name":"Ada","age":20} {}`, 400},
		{"whitespace name", `{"name":"  ","age":20}`, 400},
		{"NUL in name", `{"name":"a\u0000","age":20}`, 400},
		{"oversized name", `{"name":"` + strings.Repeat("ж", 128) + `","age":20}`, 400},
		{"age below range", `{"name":"Ada","age":0}`, 400},
		{"age above range", `{"name":"Ada","age":151}`, 400},
		{"missing password", `{"name":"Ada","age":20}`, 400},
		{"short password", `{"name":"Ada","age":20,"password":"short"}`, 400},
		{"long password in bytes", `{"name":"Ada","age":20,"password":"` + strings.Repeat("ж", 37) + `"}`, 400},
		{"oversized name in body", `{"name":"` + strings.Repeat("a", maxBodyBytes) + `","age":20}`, 413},
		{"oversized padding", `{"name":"Ada","age":20}` + strings.Repeat(" ", maxBodyBytes), 413},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkJSONError(t, request(api, "POST", "/users", tc.body), tc.status)
		})
	}
	checkJSONError(t, request(api, "POST", "/users", ""), 415)
	checkJSONError(t, request(api, "GET", "/users/0", ""), 400)
	checkJSONError(t, request(api, "GET", "/unknown", ""), 404)
	method := request(api, "POST", "/users/1", "")
	checkJSONError(t, method, 405)
	if method.Header().Get("Allow") != "GET, PUT, PATCH, DELETE" {
		t.Fatalf("unexpected Allow: %q", method.Header().Get("Allow"))
	}

	created := request(api, "POST", "/users", `{"name":" Ada ","age":1,"password":"lab-password"}`)
	if created.Code != 201 || !strings.Contains(created.Body.String(), `"name":"Ada"`) {
		t.Fatalf("expected a trimmed name at age 1, got %d %q", created.Code, created.Body)
	}
	second := request(api, "POST", "/users", `{"name":"Grace","age":150,"password":"lab-password"}`)
	if second.Code != 201 {
		t.Fatalf("age 150 should be accepted: %d %q", second.Code, second.Body)
	}
	checkJSONError(t, request(api, "POST", "/users", `{"name":"Ada","age":30,"password":"lab-password"}`), 409)
	path := second.Header().Get("Location")
	token := loginToken(t, api, "Grace", "lab-password")
	checkJSONError(t, requestAs(api, "PUT", path, `{"name":" Ada ","age":30}`, token), 409)
	current := request(api, "GET", path, "")
	if current.Code != 200 || !strings.Contains(current.Body.String(), `"name":"Grace","age":150`) {
		t.Fatalf("failed PUT changed the profile: %d %q", current.Code, current.Body)
	}
}

func TestErrorLoggingAndRecovery(t *testing.T) {
	var logs bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })

	badRequest := request(newTestHandler(t), "GET", "/users/0", "")
	checkJSONError(t, badRequest, 400)

	handler := logErrors(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("private failure details")
	}))
	failure := request(handler, "GET", "/example", "")
	checkJSONError(t, failure, 500)
	if strings.Contains(failure.Body.String(), "private failure details") {
		t.Fatal("response contains internal details")
	}

	entries := json.NewDecoder(&logs)
	for _, want := range []struct {
		Status int
		Level  string
		Path   string
	}{{400, "WARN", "/users/0"}, {500, "ERROR", "/example"}} {
		var got struct {
			Status int
			Level  string
			Path   string
		}
		if err := entries.Decode(&got); err != nil || got != want {
			t.Fatalf("log entry = %+v (%v), want %+v", got, err, want)
		}
	}
}

func checkJSONError(t *testing.T, res *httptest.ResponseRecorder, status int) {
	t.Helper()
	var body errorResponse
	if res.Code != status || res.Header().Get("Content-Type") != "application/json" ||
		json.Unmarshal(res.Body.Bytes(), &body) != nil || body.Message == "" {
		t.Fatalf("expected JSON error with status %d, got %d %q", status, res.Code, res.Body)
	}
}
