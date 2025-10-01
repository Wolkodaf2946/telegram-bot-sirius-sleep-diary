package repository

import (
	"fmt"

	"github.com/jmoiron/sqlx"
	"github.com/sirupsen/logrus"
)

const (
	usersTable              = "users"
	userStatesTable         = "user_states"
	dayReportsTable         = "day_reports"
	dayReportsStatesTable   = "day_states"
	nightReportsTable       = "night_reports"
	nightReportsStatesTable = "night_states"
)

type Config struct {
	Host     string
	Port     string
	Username string
	Password string
	DBName   string
	SSLMode  string
}

func NewPostgresDB(cfg Config) (*sqlx.DB, error) {
	logrus.Info(cfg.Host, cfg.Port, cfg.Username, cfg.DBName, cfg.Password)
	db, err := sqlx.Open("postgres", fmt.Sprintf("host=%s port=%s user=%s dbname=%s password=%s sslmode=%s", cfg.Host, cfg.Port, cfg.Username, cfg.DBName, cfg.Password, cfg.SSLMode))
	if err != nil {
		return nil, err
	}

	err = db.Ping()
	if err != nil {
		return nil, err
	}

	return db, nil
}
