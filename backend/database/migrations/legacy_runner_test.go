package migrations

import (
	"context"
	"database/sql"
)

// applyMigration reproduces only the pre-Laravel installation fixture. All
// assertions exercise production Migrate; this helper never migrates a real app.
func applyMigration(ctx context.Context, connection *sql.Conn, migration migration) error {
	tx, err := connection.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, migration.sql); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO schema_migrations(version,name,checksum) VALUES($1,$2,$3)`, migration.version, migration.name, migration.checksum); err != nil {
		return err
	}
	return tx.Commit()
}
