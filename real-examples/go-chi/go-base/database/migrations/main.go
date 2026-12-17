package migrations

import (
	"context"
	"embed"
	"fmt"

	"github.com/uptrace/bun/migrate"
)

//go:embed *.sql
var sqlMigrations embed.FS

var Migrations = migrate.NewMigrations()

func init() {
	if err := Migrations.Discover(sqlMigrations); err != nil {
		panic(err)
	}
}

// Migrate is a no-op in the in-memory demo. There is no database to migrate.
func Migrate() {
	fmt.Println("migrations skipped: all repositories run in memory")
	_ = context.Background()
}
