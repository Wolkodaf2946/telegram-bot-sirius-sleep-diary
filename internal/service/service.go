package service

import (
	"telegram-bot-sleep/internal/models"
	"telegram-bot-sleep/internal/repository"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type Authorization interface{
	GetTelegramById(telegramID int64) (models.User, bool, error)
	NewUser(userId int64) error
	IsRegistering(userId int64) bool
	HandleRegistration(update *tgbotapi.Update) error
	DeleteUser(userId int64) error
}

type Service struct {
	Authorization
}

func NewService(repos *repository.Repository, bot *tgbotapi.BotAPI) *Service {
	return &Service{
		Authorization: NewAuthService(repos.Authorization, bot),
	}
}