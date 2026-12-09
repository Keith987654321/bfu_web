package handler

import (
	"context"
	"crypto/rand"
	"database/sql"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"miniserver/lab6/internal/auth"
	"miniserver/lab6/internal/repository/postgres"
	"miniserver/lab6/internal/service"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
)

func TestPostgresAPI(t *testing.T) {
	db := newPostgresDB(t)
	applyMigration(t, db, "000001_create_users.up.sql")
	applyMigration(t, db, "000002_add_password_hash.up.sql")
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

	applyMigration(t, db, "000002_add_password_hash.down.sql")
	after := request(api, "GET", "/users/1", "")
	if after.Code != http.StatusOK || after.Body.String() != before.Body.String() {
		t.Fatalf("legacy profile after rollback = %d %s", after.Code, after.Body)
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
