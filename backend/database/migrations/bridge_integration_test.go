package migrations

import (
	"context"
	"database/sql"
	"net/url"
	"os"
	"sync"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
)

// Existing SQL data and ledger must survive adoption by Laravel's native migrator.
func TestLaravelImportsExistingHistoryConcurrently(t *testing.T) {
	if os.Getenv("RUN_DB_TESTS") != "1" {
		t.Skip("set RUN_DB_TESTS=1 to run PostgreSQL integration tests")
	}
	// Model make:migration appending a normal Go migration. It belongs only
	// to Laravel's native ledger and must not change the historical SQL audit.
	originalAll := All
	All = append(append([]db.Migration(nil), All...), db.Migration{
		Name: "2099_01_01_000000_native_extension",
		Run: func(ctx context.Context) error {
			_, err := db.Exec(ctx, "CREATE TABLE native_extension (id BIGINT PRIMARY KEY)")
			return err
		},
	})
	defer func() { All = originalAll }()
	ctx := context.Background()
	base, err := sql.Open("pgx", os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	defer base.Close()
	schema := "laravel_migration_test_" + randomHex(t, 8)
	if _, err := base.ExecContext(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	defer base.ExecContext(ctx, "DROP SCHEMA "+schema+" CASCADE")
	target, err := url.Parse(os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	q := target.Query()
	q.Set("search_path", schema)
	target.RawQuery = q.Encode()
	conn, err := db.Open(db.Config{URL: target.String(), MaxConnections: 8}, postgres.Driver)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	pool := conn.Pool()
	// Simulate the old release: immutable SQL and its checksum ledger, without
	// Laravel's migrations table. A user row proves adoption does not recreate data.
	// Reproduce a pre-Laravel deployment at immutable migration 0004.
	legacyConnection, err := pool.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := legacyConnection.ExecContext(ctx, ledgerDDL); err != nil {
		t.Fatal(err)
	}
	files, err := loadMigrations()
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files[:4] {
		if err := applyMigration(ctx, legacyConnection, file); err != nil {
			t.Fatal(err)
		}
	}
	legacyConnection.Close()
	if _, err := pool.ExecContext(ctx, `INSERT INTO users(public_id,email,password_hash,name) VALUES ('00000000-0000-4000-8000-000000000001','preserved@example.com','hash','Preserved')`); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	failures := make(chan error, 2)
	for range 2 {
		wg.Go(func() { failures <- Migrate(conn.Context(ctx)) })
	}
	wg.Wait()
	close(failures)
	for err := range failures {
		if err != nil {
			t.Fatal(err)
		}
	}
	statuses, err := (db.Migrator{DB: conn, Migrations: All}).Status(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(statuses) != len(All) {
		t.Fatalf("migration statuses=%d", len(statuses))
	}
	for _, status := range statuses {
		if status.Batch == 0 || !status.Registered {
			t.Fatalf("pending status: %+v", status)
		}
	}
	if exists, err := conn.Schema().HasTable(ctx, "native_extension"); err != nil || !exists {
		t.Fatalf("native extension missing: %v", err)
	}
	var count int
	if err := pool.QueryRowContext(ctx, `SELECT count(*) FROM users WHERE email='preserved@example.com'`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("preserved user=%d err=%v", count, err)
	}
	// A missing legacy row must fail closed even if native history is complete.
	for _, file := range files {
		if _, err := pool.ExecContext(ctx, `DELETE FROM schema_migrations WHERE version=$1`, file.version); err != nil {
			t.Fatal(err)
		}
		if err := Migrate(conn.Context(ctx)); err == nil {
			t.Fatalf("missing legacy row %d accepted", file.version)
		}
		if _, err := pool.ExecContext(ctx, `INSERT INTO schema_migrations(version,name,checksum) VALUES($1,$2,$3)`, file.version, file.name, file.checksum); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := pool.ExecContext(ctx, `ALTER TABLE schema_migrations RENAME TO hidden_legacy_ledger`); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(conn.Context(ctx)); err == nil {
		t.Fatal("missing entire legacy ledger accepted")
	}
	if _, err := pool.ExecContext(ctx, `ALTER TABLE hidden_legacy_ledger RENAME TO schema_migrations`); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.ExecContext(ctx, `UPDATE schema_migrations SET checksum='changed' WHERE version=1`); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(conn.Context(ctx)); err == nil {
		t.Fatal("checksum drift accepted after native ledger imported")
	}
}
