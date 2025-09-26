package repository

import (
	"fmt"

	"github.com/jmoiron/sqlx"
	_ "github.com/mattn/go-sqlite3"
)

const (
	usersTable              = "users"
	userStatesTable         = "user_states"
	dayReportsTable         = "day_reports"
	dayReportsStatesTable   = "day_states"
	nightReportsTable       = "night_reports"
	nightReportsStatesTable = "night_states"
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
