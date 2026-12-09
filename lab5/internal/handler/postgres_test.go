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

	"miniserver/lab5/internal/repository/postgres"
	"miniserver/lab5/internal/service"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
)

func TestPostgresAPI(t *testing.T) {
	db := newPostgresDB(t)
	applyMigration(t, db, "000001_create_users.up.sql")
	api := New(service.NewUsers(postgres.NewUsers(db)))

	empty := request(api, "GET", "/users", "")
	if empty.Code != http.StatusOK || empty.Body.String() != "[]\n" {
		t.Fatalf("empty list = %d %s", empty.Code, empty.Body)
	}
	created := request(api, "POST", "/users", `{"name":" O'Neil ","age":1}`)
	path := created.Header().Get("Location")
	if created.Code != http.StatusCreated || path == "" || !strings.Contains(created.Body.String(), `"name":"O'Neil"`) {
		t.Fatalf("create = %d, Location %q, body %s", created.Code, path, created.Body)
	}
	checkJSONError(t, request(api, "POST", "/users", `{"name":"O'Neil","age":150}`), http.StatusConflict)

	second := request(api, "POST", "/users", `{"name":"o'Neil","age":150}`)
	if second.Code != http.StatusCreated {
		t.Fatalf("case-sensitive name = %d %s", second.Code, second.Body)
	}
	checkJSONError(t, request(api, "PUT", path, `{"name":"o'Neil","age":30}`), http.StatusConflict)
	persisted := New(service.NewUsers(postgres.NewUsers(db)))
	original := request(persisted, "GET", path, "")
	if original.Code != http.StatusOK || original.Body.String() != created.Body.String() {
		t.Fatalf("persisted profile = %d %s", original.Code, original.Body)
	}
	replaced := request(persisted, "PUT", path, `{"name":"Grace","age":150}`)
	if replaced.Code != http.StatusOK || !strings.Contains(replaced.Body.String(), `"name":"Grace","age":150`) {
		t.Fatalf("replace = %d %s", replaced.Code, replaced.Body)
	}
	deleted := request(persisted, "DELETE", path, "")
	if deleted.Code != http.StatusNoContent || deleted.Body.Len() != 0 {
		t.Fatalf("delete = %d %s", deleted.Code, deleted.Body)
	}
	checkJSONError(t, request(api, "GET", path, ""), http.StatusNotFound)
	checkJSONError(t, request(api, "DELETE", path, ""), http.StatusNotFound)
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
