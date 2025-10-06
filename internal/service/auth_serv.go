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

func (a *AuthService) GetUserIds() ([]int, error) {
	return a.repo.GetUserIds()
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

func (a *AuthService) HandleRegistration(update *tgbotapi.Update) (bool, error) {
	step, err := a.repo.GetStepReg(update.Message.From.ID)
	if err != nil {
		return false, err
	}

	switch step {

	case StepAskName:

		name := update.Message.Text
		fields := strings.Fields(name)
		if len(fields) < 1 || len(fields) > 3 {
			return false, fmt.Errorf("incorrect name")
		}

		for _, val := range fields {
			if len(val) < 3 {
				return false, fmt.Errorf("incorrect name")
			}
		}

		if err := a.repo.SetName(update.Message.From.ID, StepAskGender, update.Message.Text); err != nil {
			return false, err
		}

		resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Ваш пол? (м/ж)")
		a.bot.Send(resp)
		return false, nil

	case StepAskGender:
		var g string
		gender := update.Message.Text
		switch gender {
		case "м", "М", "m", "M":
			g = "M"
		case "ж", "Ж", "w", "W":
			g = "W"
		default:
			return false, fmt.Errorf("incorrect gender")
		}
		if err := a.repo.SetGender(update.Message.From.ID, StepAskAge, g); err != nil {
			return false, err
		}
		resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Сколько вам лет?")
		a.bot.Send(resp)
		return false, nil

	case StepAskAge:
		age, err := strconv.Atoi(update.Message.Text)
		if err != nil {
			return false, fmt.Errorf("error converting to a int (age)")
		}
		if age < 12 || age > 90 {
			return false, fmt.Errorf("incorrect age")
		}

		if err := a.repo.SetAge(update.Message.From.ID, StepAskTimezone, age); err != nil {
			return false, err
		}

		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "В каком часовом поясе вы живёте?")

		var rows [][]tgbotapi.InlineKeyboardButton
		reportType := tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("Калининград. MSK-1 (UTC+2)", "zone_KALT"),
		)
		rows = append(rows, reportType)

		reportType = tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("Москва. MSK+0 (UTC+3)", "zone_MSK"),
		)
		rows = append(rows, reportType)

		reportType = tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("Самара. MSK+1 (UTC+4)", "zone_SAMT"),
		)
		rows = append(rows, reportType)

		reportType = tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("Екатеринбург. MSK+2 (UTC+5)", "zone_YEKT"),
		)
		rows = append(rows, reportType)

		reportType = tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("Омск. MSK+3 (UTC+6)", "zone_OMST"),
		)
		rows = append(rows, reportType)

		reportType = tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("Красноярск. MSK+4 (UTC+7)", "zone_KRAT"),
		)
		rows = append(rows, reportType)

		reportType = tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("Иркутск. MSK+5 (UTC+8)", "zone_IRKT"),
		)
		rows = append(rows, reportType)
		reportType = tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("Якутск. MSK+6 (UTC+9)", "zone_YAKT"),
		)
		rows = append(rows, reportType)

		reportType = tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("Владивосток. MSK+7 (UTC+10)", "zone_VLAT"),
		)
		rows = append(rows, reportType)

		reportType = tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("Магадан. MSK+8 (UTC+11)", "zone_MAGT"),
		)
		rows = append(rows, reportType)

		reportType = tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("Камчатка. MSK+9 (UTC+12)", "zone_PETT"),
		)
		rows = append(rows, reportType)

		msg.ReplyMarkup = tgbotapi.InlineKeyboardMarkup{InlineKeyboard: rows}
		a.bot.Send(msg)

		return false, nil

	case StepAskTimezone:
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Выберите ваш часовой пояс")
		a.bot.Send(msg)
		return false, nil

	case StepAskWakeupAt:
		wakeupAt := update.Message.Text

		if wakeupAt != "Откажусь" && wakeupAt != "откажусь" {
			t, err := time.Parse("15:04", wakeupAt)
			if err != nil {
				return false, fmt.Errorf("incorrect wakeup_at")
			}

			hours := t.Hour()
			minutes := t.Minute()

			if hours < 7 || hours > 12 {
				return false, fmt.Errorf("incorrect wakeup_at")
			}

			if hours == 12 && minutes > 0 {
				return false, fmt.Errorf("incorrect wakeup_at")
			}
		}

		if err := a.repo.SetWakeUpAt(update.Message.From.ID, StepCompleted, wakeupAt); err != nil {
			return false, err
		}
		if err = a.repo.SetNewUser(update.Message.From.ID); err != nil {
			return false, err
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
		return true, nil
	}
	return false, fmt.Errorf("invalid registration step")
}

func (a *AuthService) DeleteUser(userId int64) error {
	return a.repo.DeleteUser(userId)
}

func (a *AuthService) SetTimeZone(userId int64, step string, timeZone int) error {
	return a.repo.SetZone(userId, step, timeZone)
}

func (a *AuthService) GetStepReg(userId int64) (string, error) {
	return a.repo.GetStepReg(userId)
}

func (a *AuthService) GetUserTiming(userId int64) (int, string, error) {
	return a.repo.GetUserTiming(userId)
}
