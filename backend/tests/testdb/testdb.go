// Package testdb runs repository tests with the production PostgreSQL migrations.
package testdb

import (
	"os"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/db/postgres"

	"app/database/migrations"
)

func Open(t testing.TB) *db.DB {
	t.Helper()
	if os.Getenv("RUN_DB_TESTS") != "1" {
		t.Skip("set RUN_DB_TESTS=1 to run PostgreSQL integration tests")
	}
	conn, err := db.Open(db.Config{URL: os.Getenv("DATABASE_URL")}, postgres.Driver)
	if err != nil {
		t.Fatal("open test database")
	}
	t.Cleanup(func() { conn.Close() })
	if err := migrations.Migrate(conn.Context(t.Context())); err != nil {
		t.Fatalf("migrate test database: %v", err)
	}
	return conn
}
