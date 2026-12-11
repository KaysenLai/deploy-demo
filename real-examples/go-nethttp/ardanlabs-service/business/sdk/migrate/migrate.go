// Package migrate contains the database schema, migrations and seeding data.
package migrate

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"strings"

	"github.com/ardanlabs/darwin/v3"
	"github.com/ardanlabs/darwin/v3/dialects/postgres"
	"github.com/ardanlabs/darwin/v3/drivers/generic"
	"github.com/ardanlabs/service/business/sdk/sqldb"
	"github.com/jmoiron/sqlx"
)

var (
	//go:embed sql/migrate.sql
	migrateDoc string

	//go:embed sql/seed.sql
	seedDoc string

	//go:embed sql/migrate_sqlite.sql
	sqliteMigrateDoc string

	//go:embed sql/seed_sqlite.sql
	sqliteSeedDoc string
)

// Migrate attempts to bring the database up to date with the migrations
// defined in this package. SQLite is handled by replaying an idempotent
// script because the migration tool used for Postgres is Postgres-only.
func Migrate(ctx context.Context, db *sqlx.DB) error {
	if err := sqldb.StatusCheck(ctx, db); err != nil {
		return fmt.Errorf("status check database: %w", err)
	}

	if sqldb.IsSQLite(db) {
		return execScript(ctx, db, sqliteMigrateDoc)
	}

	driver, err := generic.New(db.DB, postgres.Dialect{})
	if err != nil {
		return fmt.Errorf("construct darwin driver: %w", err)
	}

	d := darwin.New(driver, darwin.ParseMigrations(migrateDoc))
	return d.Migrate()
}

// Seed runs the seed document defined in this package against db. The queries
// are run in a transaction and rolled back if any fail. The SQLite script is
// idempotent (INSERT OR IGNORE) so it can be replayed safely.
func Seed(ctx context.Context, db *sqlx.DB) (err error) {
	if err := sqldb.StatusCheck(ctx, db); err != nil {
		return fmt.Errorf("status check database: %w", err)
	}

	if sqldb.IsSQLite(db) {
		return execScript(ctx, db, sqliteSeedDoc)
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}

	defer func() {
		if errTx := tx.Rollback(); errTx != nil {
			if errors.Is(errTx, sql.ErrTxDone) {
				return
			}

			err = fmt.Errorf("rollback: %w", errTx)
			return
		}
	}()

	if _, err := tx.Exec(seedDoc); err != nil {
		return fmt.Errorf("exec: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit: %w", err)
	}

	return nil
}

// execScript executes every statement in doc one at a time. The SQLite
// driver only runs a single statement per call, and the statements in the
// SQLite scripts do not contain semicolons inside literals.
func execScript(ctx context.Context, db *sqlx.DB, doc string) error {
	for _, stmt := range strings.Split(doc, ";") {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}

		if _, err := db.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("exec %.80q: %w", stmt, err)
		}
	}

	return nil
}
