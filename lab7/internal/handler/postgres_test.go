package handler

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"miniserver/lab7/internal/auth"
	"miniserver/lab7/internal/repository/postgres"
	"miniserver/lab7/internal/service"
	"miniserver/lab7/internal/user"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
)

func TestPostgresAPI(t *testing.T) {
	db := newPostgresDB(t)
	applyAllMigrations(t, db)
	repo := postgres.NewUsers(db)
	api := New(service.NewUsers(repo), newTestAuth(t, repo))

	empty := request(api, "GET", "/users", "")
	if empty.Code != http.StatusOK || empty.Body.String() != "[]\n" {
		t.Fatalf("empty list = %d %s", empty.Code, empty.Body)
	}
	created := request(api, "POST", "/users", `{"name":" O'Neil ","age":1,"password":"lab-password"}`)
	path := created.Header().Get("Location")
	if created.Code != http.StatusCreated || path == "" || !strings.Contains(created.Body.String(), `"name":"O'Neil"`) {
		t.Fatalf("create = %d, Location %q, body %s", created.Code, path, created.Body)
	}
	token := loginToken(t, api, "O'Neil", "lab-password")
	checkJSONError(t, request(api, "POST", "/users", `{"name":"O'Neil","age":150,"password":"lab-password"}`), http.StatusConflict)

	second := request(api, "POST", "/users", `{"name":"o'Neil","age":150,"password":"lab-password"}`)
	if second.Code != http.StatusCreated {
		t.Fatalf("case-sensitive name = %d %s", second.Code, second.Body)
	}
	checkJSONError(t, requestAs(api, "PUT", path, `{"name":"o'Neil","age":30}`, token), http.StatusConflict)
	persistedRepo := postgres.NewUsers(db)
	persisted := New(service.NewUsers(persistedRepo), newTestAuth(t, persistedRepo))
	original := requestAs(persisted, "GET", "/users/me", "", token)
	if original.Code != http.StatusOK || original.Body.String() != created.Body.String() {
		t.Fatalf("persisted profile = %d %s", original.Code, original.Body)
	}
	replaced := requestAs(persisted, "PUT", path, `{"name":"Grace","age":150}`, token)
	if replaced.Code != http.StatusOK || !strings.Contains(replaced.Body.String(), `"name":"Grace","age":150`) {
		t.Fatalf("replace = %d %s", replaced.Code, replaced.Body)
	}
	loginToken(t, persisted, "Grace", "lab-password")
	deleted := requestAs(persisted, "DELETE", path, "", token)
	if deleted.Code != http.StatusNoContent || deleted.Body.Len() != 0 {
		t.Fatalf("delete = %d %s", deleted.Code, deleted.Body)
	}
	checkJSONError(t, request(api, "GET", path, ""), http.StatusNotFound)
	checkJSONError(t, requestAs(api, "GET", "/users/me", "", token), http.StatusUnauthorized)
	var events int
	if err := db.QueryRowContext(t.Context(), `SELECT COUNT(*) FROM user_events`).Scan(&events); err != nil || events != 1 {
		t.Fatalf("events after deletion = %d, %v", events, err)
	}
}

func TestPostgresMigrationPreservesProfiles(t *testing.T) {
	db := newPostgresDB(t)
	applyMigration(t, db, "000001_create_users.up.sql")
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	if _, err := db.ExecContext(ctx, `INSERT INTO users (name, age) VALUES ($1, $2)`, "Legacy", 40); err != nil {
		t.Fatal(err)
	}
	applyMigration(t, db, "000002_add_password_hash.up.sql")
	applyMigration(t, db, "000003_create_user_events.up.sql")
	applyMigration(t, db, "000004_index_user_events.up.sql")
	repo := postgres.NewUsers(db)
	api := New(service.NewUsers(repo), newTestAuth(t, repo))
	before := request(api, "GET", "/users/1", "")
	if before.Code != http.StatusOK || before.Body.String() != "{\"id\":1,\"name\":\"Legacy\",\"age\":40}\n" {
		t.Fatalf("legacy profile = %d %s", before.Code, before.Body)
	}
	checkJSONError(t, request(api, "POST", "/auth/login", `{"name":"Legacy","password":"lab-password"}`), http.StatusUnauthorized)
	hash, err := auth.HashPassword("lab-password")
	if err != nil {
		t.Fatal(err)
	}
	if updated, err := repo.SetInitialPassword(ctx, 1, hash); err != nil || !updated {
		t.Fatalf("initial password updated = %t, %v", updated, err)
	}
	if updated, err := repo.SetInitialPassword(ctx, 1, hash); err != nil || updated {
		t.Fatalf("repeated initial password updated = %t, %v", updated, err)
	}
	token := loginToken(t, api, "Legacy", "lab-password")
	profile := requestAs(api, "GET", "/users/me", "", token)
	if profile.Code != http.StatusOK || profile.Body.String() != before.Body.String() {
		t.Fatalf("legacy authenticated profile = %d %s", profile.Code, profile.Body)
	}

	list := request(api, "GET", "/users?include_event_count=true", "")
	if list.Code != http.StatusOK || !strings.Contains(list.Body.String(), `"event_count":0`) {
		t.Fatalf("legacy event count = %d %s", list.Code, list.Body)
	}
	applyMigration(t, db, "000004_index_user_events.down.sql")
	applyMigration(t, db, "000003_create_user_events.down.sql")
	loginToken(t, api, "Legacy", "lab-password")
	applyMigration(t, db, "000002_add_password_hash.down.sql")
	after := request(api, "GET", "/users/1", "")
	if after.Code != http.StatusOK || after.Body.String() != before.Body.String() {
		t.Fatalf("legacy profile after rollback = %d %s", after.Code, after.Body)
	}
}

func TestPostgresRegistrationRollback(t *testing.T) {
	db := newPostgresDB(t)
	applyAllMigrations(t, db)
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	if _, err := db.ExecContext(ctx, `ALTER TABLE user_events
		ADD CHECK (event_type <> 'registered')`); err != nil {
		t.Fatal(err)
	}
	repo := postgres.NewUsers(db)
	api := New(service.NewUsers(repo), newTestAuth(t, repo))
	data := `{"name":"Rollback","age":20,"password":"lab-password"}`
	checkJSONError(t, request(api, "POST", "/users", data), http.StatusInternalServerError)
	list := request(api, "GET", "/users", "")
	if list.Code != http.StatusOK || list.Body.String() != "[]\n" {
		t.Fatalf("list after failed event insert = %d %s", list.Code, list.Body)
	}
}

func TestPostgresConcurrentChanges(t *testing.T) {
	db := newPostgresDB(t)
	applyAllMigrations(t, db)
	repo := postgres.NewUsers(db)
	api := New(service.NewUsers(repo), newTestAuth(t, repo))
	start := make(chan struct{})
	results := make(chan *httptest.ResponseRecorder, 2)
	for range 2 {
		go func() {
			<-start
			results <- request(api, "POST", "/users", `{"name":"Race","age":21,"password":"lab-password"}`)
		}()
	}
	close(start)
	path, conflicts := "", 0
	for range 2 {
		result := <-results
		switch result.Code {
		case http.StatusCreated:
			path = result.Header().Get("Location")
		case http.StatusConflict:
			conflicts++
		default:
			t.Errorf("registration = %d %s", result.Code, result.Body)
		}
	}
	if path == "" || conflicts != 1 {
		t.Fatalf("registration path = %q, conflicts = %d", path, conflicts)
	}

	token := loginToken(t, api, "Race", "lab-password")
	start = make(chan struct{})
	for _, body := range []string{`{"name":" Renamed "}`, `{"age":42}`} {
		go func() {
			<-start
			results <- requestAs(api, "PATCH", path, body, token)
		}()
	}
	close(start)
	for range 2 {
		result := <-results
		if result.Code != http.StatusOK {
			t.Errorf("patch = %d %s", result.Code, result.Body)
		}
	}

	result := request(api, "GET", "/users?min_age=42&include_event_count=true", "")
	var list []user.User
	err := json.Unmarshal(result.Body.Bytes(), &list)
	if result.Code != http.StatusOK || err != nil || len(list) != 1 ||
		list[0].Name != "Renamed" || list[0].Age != 42 || list[0].EventCount == nil || *list[0].EventCount != 1 {
		t.Fatalf("list after updates = %d %s", result.Code, result.Body)
	}
}

func applyAllMigrations(t *testing.T, db *sql.DB) {
	t.Helper()
	for _, file := range []string{
		"000001_create_users.up.sql", "000002_add_password_hash.up.sql",
		"000003_create_user_events.up.sql", "000004_index_user_events.up.sql",
	} {
		applyMigration(t, db, file)
	}
}

func newPostgresDB(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL to run PostgreSQL integration tests")
	}
	cfg, err := pgx.ParseConfig(dsn)
	if err != nil {
		t.Fatal("invalid TEST_DATABASE_URL")
	}
	admin := stdlib.OpenDB(*cfg)
	t.Cleanup(func() { admin.Close() })

	schema := pgx.Identifier{"lab_test_" + strings.ToLower(rand.Text())}.Sanitize()
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	if _, err := admin.ExecContext(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatalf("create test schema: %v", err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if _, err := admin.ExecContext(ctx, "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Errorf("drop test schema: %v", err)
		}
	})

	testConfig := cfg.Copy()
	testConfig.RuntimeParams["search_path"] = schema
	db := stdlib.OpenDB(*testConfig)
	t.Cleanup(func() { db.Close() })
	return db
}

func applyMigration(t *testing.T, db *sql.DB, file string) {
	t.Helper()
	migration, err := os.ReadFile(filepath.Join("..", "..", "migrations", file))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	if _, err := db.ExecContext(ctx, string(migration)); err != nil {
		t.Fatalf("apply %s: %v", file, err)
	}
}
