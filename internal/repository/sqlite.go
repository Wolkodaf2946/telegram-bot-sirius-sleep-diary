package repository

import (
	"fmt"

	_ "github.com/mattn/go-sqlite3"
	"github.com/jmoiron/sqlx"
)

const (
	users = "users"
)

func NewSqliteDB(path string) (*sqlx.DB, error) {
	db, err := sqlx.Open("sqlite3", path)
	if err != nil {
		return nil, fmt.Errorf("can't open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("can't connect to database: %w", err)
	}

	return db, nil
}