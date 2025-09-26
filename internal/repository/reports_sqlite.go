package repository

import (
	"fmt"
	"telegram-bot-sleep/internal/models"
	"time"

	"github.com/jmoiron/sqlx"
)

type ReportsSqlite struct {
	db *sqlx.DB
}

func NewReportsSqlite(db *sqlx.DB) *ReportsSqlite {
	return &ReportsSqlite{db: db}
}

//-------------------------------------
func(r *ReportsSqlite) GetUserState(userID int64) (string, error) {
	var state string
	query := fmt.Sprintf("SELECT user_state FROM %s WHERE user_id=$1", usersTable)
	if err := r.db.Get(&state, query, userID); err != nil {
		return "", err
	}
	return state, nil
}

func(r *ReportsSqlite) SetUserState(userID int64, state string) error {
	var num int
	query := fmt.Sprintf("UPDATE %s SET user_state=$1 WHERE user_id=$2 RETURNING 1", usersTable)
	if err := r.db.Get(&num, query, state, userID); err != nil {
		return err
	}
	return nil
}
//-------------------------------------

func (r *ReportsSqlite) SetDateNightReport(userId int64, date time.Time) error {
	var num int
	query := fmt.Sprintf("INSERT INTO %s (user_id, date_report) VALUES ($1, $2) RETURNING 1", nightReportsStatesTable)

	if err := r.db.Get(&num, query, userId, date); err != nil {
		return err
	}

	query = fmt.Sprintf("UPDATE %s SET user_state = $1 WHERE user_id=$2 RETURNING 1", usersTable)
	if err := r.db.Get(&num, query, models.ThirdNightStage, userId); err != nil {
		return err
	}
	return nil
}

func (r *ReportsSqlite) GetDateLastNightReport(userId int64) (time.Time, error) {
	var date time.Time
	query := fmt.Sprintf("SELECT date_report FROM %s WHERE created = (SELECT MAX(created) FROM %s) AND user_id=$1", nightReportsStatesTable, nightReportsStatesTable)
	if err := r.db.Get(&date, query, userId); err != nil {
		return time.Time{}, err
	}
	return date, nil
}

