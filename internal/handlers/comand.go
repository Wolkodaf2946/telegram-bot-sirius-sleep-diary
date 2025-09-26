package bot

import (
	"fmt"
	"net/http"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func (h *Handler) handleStart(update *tgbotapi.Update) {
	user, ok, err := h.services.GetTelegramById(update.Message.From.ID)
	if err != nil {
		newErrorResponse(h, http.StatusBadRequest, err.Error(), update.Message.Chat.ID, true)
		return
	}
	if ok {
		resp := tgbotapi.NewMessage(update.Message.Chat.ID, fmt.Sprintf("Рад приветствовать, %s! Регистрация уже пройдена", user.Name))
		createKeyboard(&resp)

		h.bot.Send(resp)
		return
	}
	if err := h.services.NewUser(update.Message.From.ID); err != nil {
		newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.Message.Chat.ID, true)
		return
	}
	resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Рад приветствовать! Как я могу к вам обращаться? Напишите фамилию и имя")
	h.bot.Send(resp)
}

func (h *Handler) handleHelp(update *tgbotapi.Update) {
	resp := tgbotapi.NewMessage(update.Message.Chat.ID,
		"Доступные команды:\n/start — начать\n/help — помощь\n/delete_user — выйти и удалить свой профиль")
	h.bot.Send(resp)
}

func (h *Handler) handleDelete(update *tgbotapi.Update) {
	if err := h.services.DeleteUser(update.Message.From.ID); err != nil {
		newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.Message.Chat.ID, true)
		return
	}
	resp := tgbotapi.NewMessage(update.Message.Chat.ID, "До свидания!")
	resp.ReplyMarkup = tgbotapi.NewRemoveKeyboard(true)
	h.bot.Send(resp)
}

//-------------

func createKeyboard(resp *tgbotapi.MessageConfig) {
	resp.ReplyMarkup = tgbotapi.NewReplyKeyboard(
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("Заполнить дневник сна"),
			tgbotapi.NewKeyboardButton("Получить отчёт"),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("Настройки"),
		),
	)
}