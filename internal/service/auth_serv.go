package service

import (
	"fmt"
	"strconv"
	"strings"
	"telegram-bot-sleep/internal/models"
	"telegram-bot-sleep/internal/repository"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

const (
	StepAskName     = "ask_name"
	StepAskGender   = "ask_gender"
	StepAskAge      = "ask_age"
	StepAskTimezone = "ask_timezone"
	StepAskWakeupAt = "ask_wakeup_at"
	StepCompleted   = "completed"
)

type AuthService struct {
	repo repository.Authorization
	bot  *tgbotapi.BotAPI
}

func NewAuthService(repo repository.Authorization, bot *tgbotapi.BotAPI) *AuthService {
	return &AuthService{repo: repo, bot: bot}
}

func (a *AuthService) GetTelegramById(telegramID int64) (models.User, bool, error) {
	user, err := a.repo.GetTelegramById(telegramID)
	if err != nil {
		if err.Error() == "sql: no rows in result set" {
			return models.User{}, false, nil
		}
		return models.User{}, false, err
	}
	return user, true, nil
}

func (a *AuthService) GetTelegramByIdState(telegramID int64) (bool, error) {
	err := a.repo.GetTelegramByIdState(telegramID)
	if err != nil {
		if err.Error() == "sql: no rows in result set" {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (a *AuthService) NewUser(userId int64) error {
	return a.repo.NewUser(userId, StepAskName)
}

func (a *AuthService) IsRegistering(userId int64) bool {
	return a.repo.IsRegistering(userId)
}

func (a *AuthService) GetUserName(userId int64) (string, error) {
	return a.repo.GetUserName(userId)
}

func (a *AuthService) HandleRegistration(update *tgbotapi.Update) error {
	step, err := a.repo.GetStepReg(update.Message.From.ID)
	if err != nil {
		return err
	}

	switch step {

	case StepAskName:

		name := update.Message.Text
		fields := strings.Fields(name)
		if len(fields) < 1 || len(fields) > 3 {
			return fmt.Errorf("incorrect name")
		}

		for _, val := range fields {
			if len(val) < 3 {
				return fmt.Errorf("incorrect name")
			}
		}

		if err := a.repo.SetName(update.Message.From.ID, StepAskGender, update.Message.Text); err != nil {
			return err
		}

		resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Ваш пол? (м/ж)")
		a.bot.Send(resp)
		return nil

	case StepAskGender:
		var g string
		gender := update.Message.Text
		switch gender {
		case "м", "М":
			g = "M"
		case "ж", "Ж":
			g = "W"
		default:
			return fmt.Errorf("incorrect gender")
		}
		if err := a.repo.SetGender(update.Message.From.ID, StepAskAge, g); err != nil {
			return err
		}
		resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Сколько вам лет?")
		a.bot.Send(resp)
		return nil

	case StepAskAge:
		age, err := strconv.Atoi(update.Message.Text)
		if err != nil {
			return fmt.Errorf("error converting to a int (age)")
		}
		if age < 12 || age > 90 {
			return fmt.Errorf("incorrect age")
		}

		if err := a.repo.SetAge(update.Message.From.ID, StepAskTimezone, age); err != nil {
			return err
		}
		resp := tgbotapi.NewMessage(update.Message.Chat.ID, "В каком часовом поясе вы находитесь относительно Москвы\n\n(например, Сочи - '0', Калининград - '-1', Екатеринбург - '2' и т.д.)")
		a.bot.Send(resp)
		return nil

	case StepAskTimezone:
		zone, err := strconv.Atoi(update.Message.Text)
		if err != nil {
			return fmt.Errorf("error converting to a int (zone)")
		}

		if zone < -2 || zone > 12 {
			return fmt.Errorf("incorrect zone")
		}

		if err := a.repo.SetZone(update.Message.From.ID, StepAskWakeupAt, zone); err != nil {
			return err
		}
		resp := tgbotapi.NewMessage(update.Message.Chat.ID, "В какое время вам удобнее всего получать напоминание о заполнении ежедневного опроса. Доступное время с 7 до 12 утра. Время укажите в формате HH:MM.\n\nЕсли же вам не нужны напоминания, то напишите: 'откажусь'")
		a.bot.Send(resp)
		return nil

	case StepAskWakeupAt:
		wakeupAt := update.Message.Text

		if wakeupAt != "Откажусь" && wakeupAt != "откажусь" {
			t, err := time.Parse("15:04", wakeupAt)
			if err != nil {
				return fmt.Errorf("incorrect wakeup_at")
			}

			hours := t.Hour()
			minutes := t.Minute()

			if hours < 9 || hours > 12 {
				return fmt.Errorf("incorrect wakeup_at")
			}

			if hours == 12 && minutes > 0 {
				return fmt.Errorf("incorrect wakeup_at")
			}
		}

		if err := a.repo.SetWakeUpAt(update.Message.From.ID, StepCompleted, wakeupAt); err != nil {
			return err
		}
		if err = a.repo.SetNewUser(update.Message.From.ID); err != nil {
			return err
		}
		resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Отлично! Вы успешно зарегистрировались\n\nСводка по всем командам - /help")
		resp.ReplyMarkup = tgbotapi.NewReplyKeyboard(
			tgbotapi.NewKeyboardButtonRow(
				tgbotapi.NewKeyboardButton("Заполнить дневник сна"),
			),
			tgbotapi.NewKeyboardButtonRow(
				tgbotapi.NewKeyboardButton("Сделать экспорт отчётов"),
			),
		)
		a.bot.Send(resp)
		return nil
	}
	return fmt.Errorf("invalid registration step")
}

func (a *AuthService) DeleteUser(userId int64) error {
	return a.repo.DeleteUser(userId)
}
