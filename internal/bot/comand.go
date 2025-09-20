package bot

import tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

func (h *Handler) handleCommand(update tgbotapi.Update) {
	switch update.Message.Command() {
	case "start":
		h.handleStart(update)
	case "help":
		h.handleHelp(update)
	default:
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Неизвестная команда")
		h.bot.Send(msg)
	}
}

func (h *Handler) handleText(update tgbotapi.Update) {
	msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Я пока отвечаю только на команды. Попробуйте /help.")
	h.bot.Send(msg)
}

func (h *Handler) handleStart(update tgbotapi.Update) {
	msg := tgbotapi.NewMessage(update.Message.Chat.ID,
		"Привет! Я дневник сна.\nСкоро будем собирать данные о вашем сне.")
	h.bot.Send(msg)
}

func (h *Handler) handleHelp(update tgbotapi.Update) {
	msg := tgbotapi.NewMessage(update.Message.Chat.ID,
		"Доступные команды:\n/start — начать\n/help — помощь")
	h.bot.Send(msg)
}