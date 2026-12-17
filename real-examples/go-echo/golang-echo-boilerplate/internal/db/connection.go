package db

import (
	"fmt"

	"github.com/nix-united/golang-echo-boilerplate/internal/config"
	"github.com/nix-united/golang-echo-boilerplate/internal/models"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// NewGormDB opens the database connection. Upstream only supports MySQL; the
// local sample adds a SQLite branch (DB_DRIVER=sqlite) so the service can run
// without an external database server.
func NewGormDB(cfg config.DBConfig) (*gorm.DB, error) {
	if isSQLite(cfg.Driver) {
		return newSQLiteDB(cfg)
	}

	db, err := gorm.Open(mysqlOpen(dsn(cfg)), &gorm.Config{
		Logger: newLoggerAdapter(),
	})
	if err != nil {
		return nil, fmt.Errorf("open db connection: %w", err)
	}

	return db, nil
}

func isSQLite(driver string) bool {
	return driver == "sqlite" || driver == "sqlite3"
}

func newSQLiteDB(cfg config.DBConfig) (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open(cfg.Name), &gorm.Config{
		Logger: newLoggerAdapter(),
	})
	if err != nil {
		return nil, fmt.Errorf("open sqlite db connection: %w", err)
	}

	// The upstream goose migration (migrations/*.sql) is MySQL specific, so the
	// SQLite sample creates the schema with GORM AutoMigrate instead.
	if err := db.AutoMigrate(&models.User{}, &models.Post{}, &models.OAuthProviders{}); err != nil {
		return nil, fmt.Errorf("auto migrate sqlite schema: %w", err)
	}

	return db, nil
}

func dsn(c config.DBConfig) string {
	return fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?charset=utf8&parseTime=True&loc=Local",
		c.User, c.Password, c.Host, c.Port, c.Name,
	)
}
