package repository

import "github.com/jmoiron/sqlx"

type AuthSqlite struct {
	db *sqlx.DB
}

func NewAuthSqlite(db *sqlx.DB) *AuthSqlite {
	return &AuthSqlite{db: db}
}