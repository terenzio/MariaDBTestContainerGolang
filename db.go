package main

import (
	"database/sql"
	_ "github.com/go-sql-driver/mysql"
)

var SetupDB = func() (*sql.DB, error) {
	// Update with your MariaDB connection string
	return sql.Open("mysql", "user:password@tcp(localhost:3306)/testdb")
}
