package bot

import (
	"net/http"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func (h *Handler) isRegistering(userId int64) bool {
	return h.services.IsRegistering(userId)
}

func (h *Handler) handleRegistration(update *tgbotapi.Update) {
	err := h.services.HandleRegistration(update)
	if err != nil {
		if err.Error() == "incorrect name" {
			h.bot.Send(tgbotapi.NewMessage(update.Message.Chat.ID, "Не думаю, что будет правильно к вам так обращаться. Попробуйте по-другому"))
			newErrorResponse(h, http.StatusBadRequest, err.Error(), update.Message.Chat.ID, false)
			return
		} else if err.Error() == "incorrect gender" {
			h.bot.Send(tgbotapi.NewMessage(update.Message.Chat.ID, "Не смог разобрать какой у вас пол. Напишите какой у вас пол в виде 'м' или 'ж'"))
			newErrorResponse(h, http.StatusBadRequest, err.Error(), update.Message.Chat.ID, false)
			return
		} else if err.Error() == "error converting to a int (age)" || err.Error() == "incorrect age"{
			h.bot.Send(tgbotapi.NewMessage(update.Message.Chat.ID, "Не смог понять сколько вам лет. Напишите число ваших лет"))
			newErrorResponse(h, http.StatusBadRequest, err.Error(), update.Message.Chat.ID, false)
			return
		} else if err.Error() == "error converting to a int (zone)" || err.Error() == "incorrect zone" {
			h.bot.Send(tgbotapi.NewMessage(update.Message.Chat.ID, "Не смог понять в каком часовом поясе вы находитесь"))
			newErrorResponse(h, http.StatusBadRequest, err.Error(), update.Message.Chat.ID, false)
			return
		} else if err.Error() == "error converting to a int (wakeup_at)" || err.Error() == "incorrect wakeup_at" {
			h.bot.Send(tgbotapi.NewMessage(update.Message.Chat.ID, "Не смог понять в какое время вы бы хотели получать уведомления"))
			newErrorResponse(h, http.StatusBadRequest, err.Error(), update.Message.Chat.ID, false)
			return
		}
		newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.Message.Chat.ID, true)
		return
	}
}
