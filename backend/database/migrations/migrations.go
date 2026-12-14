// Package migrations registers the immutable devlab-board PostgreSQL schema.
package migrations

import (
	"context"
	"fmt"

	"go.laravel.com/db"
)

// All is consumed by Laravel's migrate and migrate:status commands. The legacy
// ledger is retained: an existing installation imports history without replaying DDL.
var All = []db.Migration{
	{Name: "0001_auth_foundation.sql", Run: runSQL("0001_auth_foundation.sql")},
	{Name: "0002_finance_summary.sql", Run: runSQL("0002_finance_summary.sql")},
	{Name: "0003_finance_recent_transaction_index.sql", Run: runSQL("0003_finance_recent_transaction_index.sql")},
	{Name: "0004_finance_account_recent_index.sql", Run: runSQL("0004_finance_account_recent_index.sql")},
	{Name: "0005_laravel_sessions_and_cache.sql", Run: runSQL("0005_laravel_sessions_and_cache.sql")},
}

func runSQL(name string) func(context.Context) error {
	files, err := loadMigrations()
	if err != nil {
		panic(err)
	}
	var file migration
	for _, candidate := range files {
		if candidate.name == name {
			file = candidate
			break
		}
	}
	if file.name == "" {
		panic("missing migration " + name)
	}
	return func(ctx context.Context) error {
		conn := db.From(ctx)
		if _, err := conn.Exec(ctx, "SELECT pg_advisory_xact_lock(?)", migrationLockID); err != nil {
			return err
		}
		if _, err := conn.Unprepared(ctx, ledgerDDL); err != nil {
			return err
		}
		rows, err := db.Table("schema_migrations").Where("version", "=", file.version).Get[ledgerRow](ctx)
		if err != nil {
			return err
		}
		if len(rows) > 0 {
			return checkRecord(file, rows[0])
		}
		if _, err := conn.Unprepared(ctx, file.sql); err != nil {
			return fmt.Errorf("apply migration %d: %w", file.version, err)
		}
		return db.Table("schema_migrations").Insert(ctx, db.Values{"version": file.version, "name": file.name, "checksum": file.checksum})
	}
}

const ledgerDDL = `CREATE TABLE IF NOT EXISTS schema_migrations (
 version BIGINT PRIMARY KEY, name TEXT NOT NULL UNIQUE, checksum TEXT NOT NULL,
 applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW())`

type ledgerRow struct {
	Version        int64
	Name, Checksum string
}

func checkRecord(file migration, row ledgerRow) error {
	if row.Checksum != file.checksum {
		return fmt.Errorf("migration %d checksum changed after application", file.version)
	}
	if row.Name != file.name {
		return fmt.Errorf("migration %d name changed after application", file.version)
	}
	return nil
}

// Verify checks every legacy checksum, including migrations skipped by Laravel.
// Call on startup even if deployment already ran the migrate CLI command.
func Verify(ctx context.Context) error {
	files, err := loadMigrations()
	if err != nil {
		return err
	}
	statuses, err := (db.Migrator{DB: db.From(ctx), Migrations: All}).Status(ctx)
	if err != nil {
		return err
	}
	applied := make(map[string]bool, len(statuses))
	for _, status := range statuses {
		applied[status.Name] = status.Batch > 0
	}
	exists, err := db.From(ctx).Schema().HasTable(ctx, "schema_migrations")
	if err != nil {
		return err
	}
	rows := []ledgerRow{}
	if exists {
		rows, err = db.Table("schema_migrations").Get[ledgerRow](ctx)
		if err != nil {
			return err
		}
	}
	byVersion := make(map[int64]migration, len(files))
	for _, file := range files {
		byVersion[file.version] = file
	}
	present := make(map[int64]bool, len(rows))
	for _, row := range rows {
		file, ok := byVersion[row.Version]
		if !ok {
			return fmt.Errorf("unknown applied migration %d", row.Version)
		}
		if err := checkRecord(file, row); err != nil {
			return err
		}
		present[row.Version] = true
	}
	for _, file := range files {
		if applied[file.name] && !present[file.version] {
			return fmt.Errorf("migration %d missing from schema_migrations despite native applied history", file.version)
		}
	}
	return nil
}

// Migrate uses Laravel's advisory-locking migrator and audits the legacy ledger.
// ctx must carry the Laravel app or a db.DB.Context.
func Migrate(ctx context.Context) error {
	if err := Verify(ctx); err != nil {
		return err
	}
	if _, err := (db.Migrator{DB: db.From(ctx), Migrations: All}).Migrate(ctx); err != nil {
		return err
	}
	return Verify(ctx)
}
