package db

import (
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// mysqlOpen keeps the MySQL driver isolated so the SQLite path does not depend
// on it at call time.
func mysqlOpen(dsn string) gorm.Dialector {
	return mysql.Open(dsn)
}
