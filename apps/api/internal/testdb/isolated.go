// Package testdb runs PostgreSQL integration tests against disposable,
// independently committed schemas. Never point TEST_DATABASE_URL at production.
package testdb

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// New applies all Up migrations and both sets of synthetic fixtures. Workers
// must commit their leases so isolating tests with a rollback is insufficient.
func New(t testing.TB) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL required for PostgreSQL integration")
	}
	ctx := context.Background()
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	schema := "test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	cfg.ConnConfig.RuntimeParams["search_path"] = schema + ",public"
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(file), "../../../..")
	migrations, err := filepath.Glob(filepath.Join(root, "database/migrations/*.sql"))
	if err != nil || len(migrations) == 0 {
		t.Fatalf("missing migrations in %q: %v", root, err)
	}
	replaceSchema := regexp.MustCompile(`\blink\b`)
	load := func(path string) string {
		body, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		up, _, _ := strings.Cut(string(body), "-- +goose Down")
		return replaceSchema.ReplaceAllString(up, schema)
	}
	// Pre-install btree_gist into public, never into the disposable schema.
	if _, err = pool.Exec(ctx, "CREATE EXTENSION IF NOT EXISTS btree_gist WITH SCHEMA public"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := pool.Exec(ctx, "DROP SCHEMA IF EXISTS "+schema+" CASCADE"); err != nil {
			t.Error(err)
		}
	})
	for _, path := range migrations {
		if _, err = pool.Exec(ctx, "BEGIN;\n"+load(path)+"\nCOMMIT;"); err != nil {
			t.Fatalf("migration %s: %v", path, err)
		}
	}
	for _, path := range []string{"docs/data/seed.sql", "database/seed.sql"} {
		if _, err = pool.Exec(ctx, load(filepath.Join(root, path))); err != nil {
			t.Fatalf("fixture %s: %v", path, err)
		}
	}
	return pool
}
