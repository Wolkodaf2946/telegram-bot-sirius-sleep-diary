package service

import (
	"telegram-bot-sleep/internal/models"
	"telegram-bot-sleep/internal/repository"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type Service struct {
	Authorization
	Reports
}

type Authorization interface {
	GetTelegramById(telegramID int64) (models.User, bool, error)
	NewUser(userId int64) error
	IsRegistering(userId int64) bool
	HandleRegistration(update *tgbotapi.Update) error
	DeleteUser(userId int64) error
}

type Reports interface {
	GetUserState(userID int64) (string, error)
	SetUserState(userID int64, state string) error
	//----
	SetDateNightReport(userId int64, date string) error
	SetIntoBedNightReport(update *tgbotapi.Update) error
}

func NewService(repos *repository.Repository, bot *tgbotapi.BotAPI) *Service {
	return &Service{
		Authorization: NewAuthService(repos.Authorization, bot),
		Reports:       NewReportsService(repos.Reports, bot),
	}
}
