package database

import "database/sql"

// Alive is a no-op in the database-free demo; no connection probe is made.
func Alive(db *sql.DB) {
	_ = db
}
