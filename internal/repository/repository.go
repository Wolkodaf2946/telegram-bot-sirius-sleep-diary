package repository

import (
	"telegram-bot-sleep/internal/models"
	"time"

	"github.com/jmoiron/sqlx"
)
type Repository struct {
	Authorization
	Reports
}

type Authorization interface {
	GetTelegramById(telegramID int64) (models.User, error)
	NewUser(userId int64, stepAskName string) error
	IsRegistering(userId int64) bool
	GetStepReg(userId int64) (string, error)
	//----
	SetName(userId int64, step string, userName string) error
	SetGender(userId int64, step string, gender string) error
	SetAge(userId int64, step string, age int) error
	SetZone(userId int64, step string, timeZone int) error
	SetWakeUpAt(userId int64, step string, wakeUpAt int) error
	SetNewUser(userId int64) error
	//----
	DeleteUser(userId int64) error
}

type Reports interface {
	GetUserState(userID int64) (string, error)
	SetUserState(userID int64, state string) error
	//----
	SetDateNightReport(userId int64, date time.Time) error
	GetDateLastNightReport(userId int64) (time.Time, error)
	SetIntoBedNightReport(userId int64 ,timeIntoBed time.Time)
}

func NewRepository(db *sqlx.DB) *Repository {
	return &Repository{
		Authorization: NewAuthSqlite(db),
		Reports: NewReportsSqlite(db),
	}
}
