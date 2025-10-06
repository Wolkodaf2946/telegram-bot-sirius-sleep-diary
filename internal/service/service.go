package service

import (
	"telegram-bot-sleep/internal/models"
	"telegram-bot-sleep/internal/repository"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type Service struct {
	Authorization
	Reports
}

type Authorization interface {
	GetUserIds() ([]int, error)
	GetTelegramById(telegramID int64) (models.User, bool, error)
	GetTelegramByIdState(telegramID int64) (bool, error)
	NewUser(userId int64) error
	IsRegistering(userId int64) bool
	HandleRegistration(update *tgbotapi.Update) (bool, error)
	DeleteUser(userId int64) error
	GetUserName(userId int64) (string, error)
	SetTimeZone(userId int64, step string, timeZone int) error
	GetStepReg(userId int64) (string, error)
	GetUserTiming(userId int64) (int, string, error)
}

type Reports interface {
	GetUserState(userID int64) (string, error)
	SetUserState(userID int64, state string) error
	GetDateCreateReports(update *tgbotapi.Update, data string) ([]time.Time, error)
	DeleteLastReport(userId int64, format string) error
	//----
	SetDateNightReport(userId int64, date string) error
	SetIntoBedNightReport(update *tgbotapi.Update) error
	SetFallAsleep(update *tgbotapi.Update) error
	SetNightAwakenings(update *tgbotapi.Update) (int, error)
	SetStayingAwake(update *tgbotapi.Update) error
	SetNightWokeUp(update *tgbotapi.Update) error
	SetNightOutBed(update *tgbotapi.Update) error
	SetNightPoints(update *tgbotapi.Update) (string, error)
	//----
	SetDateDayReport(userId int64, date string) error
	SetDaySleep(update *tgbotapi.Update) (bool, error)
	SetBeginSleep(update *tgbotapi.Update) error
	SetDurationSleep(update *tgbotapi.Update) error
	SetPhysicalActivity(update *tgbotapi.Update) error
	SetDrinkCaffein(update *tgbotapi.Update) (string, bool, error)
	SetQuantityCaffein(update *tgbotapi.Update) error
	SetLastAppointment(update *tgbotapi.Update) (string, error)
	//----
	GetAllNightReports(update *tgbotapi.Update) ([]models.NightReport, error)
	GetAllDayReports(update *tgbotapi.Update) ([]models.DayReport, error)
	GetAllMetrics(update *tgbotapi.Update) ([]models.Metrics, error)
}

func NewService(repos *repository.Repository, bot *tgbotapi.BotAPI) *Service {
	return &Service{
		Authorization: NewAuthService(repos.Authorization, bot),
		Reports:       NewReportsService(repos.Reports, bot),
	}
}
