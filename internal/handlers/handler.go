package bot

import (
	"context"
	"telegram-bot-sleep/internal/service"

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
			if update.Message == nil {
				continue
			}
			if update.Message.IsCommand() {
				h.handleCommand(&update)
			} else if h.isRegistering(update.Message.From.ID){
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
	resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Я пока отвечаю только на команды. Попробуйте /help.")
	h.bot.Send(resp)
}
