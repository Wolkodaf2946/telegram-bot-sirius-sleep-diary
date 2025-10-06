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
	GetUserIds() ([]int, error)
	GetTelegramById(telegramID int64) (models.User, error)
	GetTelegramByIdState(telegramID int64) error
	NewUser(userId int64, stepAskName string) error
	IsRegistering(userId int64) bool
	GetStepReg(userId int64) (string, error)
	//----
	SetName(userId int64, step string, userName string) error
	SetGender(userId int64, step string, gender string) error
	SetAge(userId int64, step string, age int) error
	SetZone(userId int64, step string, timeZone int) error
	SetWakeUpAt(userId int64, step string, wakeUpAt string) error
	SetNewUser(userId int64) error
	//----
	DeleteUser(userId int64) error
	GetUserName(userId int64) (string, error)
	GetUserTiming(userId int64) (int, string, error)
}

type Reports interface {
	GetUserState(userID int64) (string, error)
	SetUserState(userID int64, state string) error
	GetDateCreateDaysReports(userId int64) ([]time.Time, error)
	GetDateCreateNightsReports(userId int64) ([]time.Time, error)
	GetTimeIntoBed(userId int64, date time.Time) (time.Time, error)
	GetTimeFallAsleep(userId int64, date time.Time) (time.Time, error)
	GetTimeWokeUp(userId int64, date time.Time) (time.Time, error)
	DeleteLastReport(userId int64, format string) error
	//----
	SetDateNightReport(userId int64, date time.Time) error
	GetDateLastNightReport(userId int64) (time.Time, error)
	SetIntoBedNightReport(userId int64, timeIntoBed time.Time, date time.Time) error
	SetFallAsleep(userId int64, timeFallAsleep time.Time, date time.Time) error
	SetNightAwakenings(userId int64, quantity int, date time.Time) error
	SetStayingAwake(userId int64, quantity int, date time.Time) error
	SetNightWokeUp(userId int64, timeWokeUp time.Time, date time.Time) error
	SetNightOutBed(userId int64, timeOutBed time.Time, date time.Time) error
	SetNightPoints(userId int64, score int, date time.Time) error
	CreateNightReport(userId int64, date time.Time) error
	//----
	SetDateDayReport(userId int64, date time.Time) error
	GetDateLastDayReport(userId int64) (time.Time, error)
	SetDaySleep(userId int64, flag bool, date time.Time) (bool, error)
	SetBeginSleep(userId int64, timeBeginSleep time.Time, date time.Time) error
	SetDurationSleep(userId int64, minutes int, date time.Time) error
	SetPhysicalActivity(userId int64, activity string, date time.Time) error
	SetDrinkCaffein(userId int64, flag bool, date time.Time) error
	SetQuantityCaffein(userId int64, count int, date time.Time) error
	SetLastAppointment(userId int64, timeLastAppointment time.Time, date time.Time) error
	CreateDayReport(userId int64, date time.Time) error
	//----
	GetAllNightReports(userId int64) ([]models.NightReport, error)
	GetAllDayReports(userId int64) ([]models.DayReport, error)
}

func NewRepository(db *sqlx.DB) *Repository {
	return &Repository{
		Authorization: NewAuthPostgres(db),
		Reports:       NewReportsPostgres(db),
	}
}
