package bot

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"telegram-bot-sleep/internal/service"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/sirupsen/logrus"
)

type Handler struct {
	services *service.Service
	bot      *tgbotapi.BotAPI
}

func NewHandler(services *service.Service, bot *tgbotapi.BotAPI) *Handler {
	return &Handler{services: services, bot: bot}
}

func (h *Handler) Start(ctx context.Context) {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60
	updates := h.bot.GetUpdatesChan(u)

	for {
		select {
		case update := <-updates:
			if update.CallbackQuery != nil {
				h.handleCallbackQuery(&update)
				continue
			}
			if update.Message == nil {
				continue
			}

			if update.Message.IsCommand() {
				h.handleCommand(&update)
			} else if h.isRegistering(update.Message.From.ID) {
				h.handleRegistration(&update)
			} else {
				h.handleText(&update)
			}
		case <-ctx.Done():
			logrus.Info("Остановка бота...")
			return
		}
	}
}

func (h *Handler) handleCommand(update *tgbotapi.Update) {
	switch update.Message.Command() {
	case "start":
		h.handleStart(update)
	case "help":
		h.handleHelp(update)
	case "delete_user":
		h.handleDelete(update)
	default:
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Неизвестная команда")
		h.bot.Send(msg)
	}
}

func (h *Handler) handleText(update *tgbotapi.Update) {
	switch update.Message.Text {
	case "📝 Заполнить дневник сна":
		h.handleCalendar(update)
	default:
		resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Я пока отвечаю только на команды. Попробуйте /help.")
		h.bot.Send(resp)
	}

}

func (h *Handler) handleCallbackQuery(update *tgbotapi.Update) {
	callback := tgbotapi.NewCallback(update.CallbackQuery.ID, "")
	if _, err := h.bot.Request(callback); err != nil {
		newErrorResponse(h, http.StatusInternalServerError, fmt.Sprintf("Ошибка ответа на callback: %s", err), update.Message.Chat.ID, true)
		return
	}

	query := update.CallbackQuery
	data := query.Data
	// если просто пустая кнопка-заглушка
	if data == "ignore" {
		return
	}

	if strings.HasPrefix(data, "prev_") || strings.HasPrefix(data, "next_") {
		parts := strings.Split(data, "_")
		if len(parts) != 3 {
			return
		}

		direction := parts[0] // prev или next
		year, err := strconv.Atoi(parts[1])
		if err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.Message.Chat.ID, true)
			return
		}
		monthInt, err := strconv.Atoi(parts[2])
		if err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.Message.Chat.ID, true)
			return
		}
		month := time.Month(monthInt)

		// валидация для последнего месяца (наступил ли)
		now := time.Now().Month()

		// корректируем месяц
		if direction == "prev" {
			month--
			if month < time.January {
				month = time.December
				year--
			}
		} else if direction == "next" {
			if month == now {
				return
			}
			month++
			if month > time.December {
				month = time.January
				year++
			}
		}

		// строим новый календарь
		markup := buildCalendar(year, month)

		// обновляем сообщение
		edit := tgbotapi.NewEditMessageReplyMarkup(
			query.Message.Chat.ID,
			query.Message.MessageID,
			markup,
		)
		h.bot.Send(edit)

		return
	}

	// если дата выбрана (например, 2025-09-23)
	if matched, _ := regexp.MatchString(`\d{4}-\d{2}-\d{2}`, data); matched {
		msg := tgbotapi.NewMessage(query.Message.Chat.ID, "Вы выбрали дату: "+data)
		h.bot.Send(msg)
		return
	}
}
