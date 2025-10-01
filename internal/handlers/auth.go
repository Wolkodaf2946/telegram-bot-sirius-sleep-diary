package bot

import (
	"net/http"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func (h *Handler) isRegistering(userId int64) bool {
	return h.services.IsRegistering(userId)
}

func (h *Handler) handleRegistration(update *tgbotapi.Update) bool {
	ok, err := h.services.HandleRegistration(update)
	if err != nil {
		if err.Error() == "incorrect name" {
			h.bot.Send(tgbotapi.NewMessage(update.Message.Chat.ID, "Не думаю, что будет правильно к вам так обращаться. Попробуйте по-другому"))
			newErrorResponse(h, http.StatusBadRequest, err.Error(), update.Message.Chat.ID, false)
			return false
		} else if err.Error() == "incorrect gender" {
			h.bot.Send(tgbotapi.NewMessage(update.Message.Chat.ID, "Не смог разобрать какой у вас пол. Напишите какой у вас пол в виде 'м' или 'ж'"))
			newErrorResponse(h, http.StatusBadRequest, err.Error(), update.Message.Chat.ID, false)
			return false
		} else if err.Error() == "error converting to a int (age)" || err.Error() == "incorrect age" {
			h.bot.Send(tgbotapi.NewMessage(update.Message.Chat.ID, "Не смог понять сколько вам лет. Напишите число ваших лет"))
			newErrorResponse(h, http.StatusBadRequest, err.Error(), update.Message.Chat.ID, false)
			return false
		} else if err.Error() == "error converting to a int (zone)" || err.Error() == "incorrect zone" {
			h.bot.Send(tgbotapi.NewMessage(update.Message.Chat.ID, "Не смог понять в каком часовом поясе вы находитесь"))
			newErrorResponse(h, http.StatusBadRequest, err.Error(), update.Message.Chat.ID, false)
			return false
		} else if err.Error() == "incorrect wakeup_at" {
			h.bot.Send(tgbotapi.NewMessage(update.Message.Chat.ID, "Не смог понять в какое время вы бы хотели получать уведомления"))
			newErrorResponse(h, http.StatusBadRequest, err.Error(), update.Message.Chat.ID, false)
			return false
		}
		newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.Message.Chat.ID, true)
		return false
	}
	return ok
}

func (h *Handler) SetTimeZone(update *tgbotapi.Update, data string) {
	parts := strings.Split(data, "_")
	if len(parts) != 2 {
		newErrorResponse(h, http.StatusInternalServerError, "SetTimeZone. Split", update.CallbackQuery.Message.Chat.ID, true)
		return
	}

	step, err := h.services.GetStepReg(update.CallbackQuery.Message.Chat.ID)
	if err != nil {
		newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.CallbackQuery.Message.Chat.ID, true)
		return
	}

	if step != "ask_timezone" {
		resp := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, "Вы не можете сейчас этим воспользоваться")
		h.bot.Send(resp)
		newErrorResponse(h, http.StatusInternalServerError, "you can't use it now", update.CallbackQuery.Message.Chat.ID, false)
		return
	}

	switch parts[1] {
	case "KALT":
		if err := h.services.SetTimeZone(update.CallbackQuery.Message.Chat.ID, "ask_wakeup_at", -1); err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.CallbackQuery.Message.Chat.ID, true)
			return
		}
	case "MSK":
		if err := h.services.SetTimeZone(update.CallbackQuery.Message.Chat.ID, "ask_wakeup_at", 0); err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.CallbackQuery.Message.Chat.ID, true)
			return
		}
	case "SAMT":
		if err := h.services.SetTimeZone(update.CallbackQuery.Message.Chat.ID, "ask_wakeup_at", 1); err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.CallbackQuery.Message.Chat.ID, true)
			return
		}
	case "YEKT":
		if err := h.services.SetTimeZone(update.CallbackQuery.Message.Chat.ID, "ask_wakeup_at", 2); err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.CallbackQuery.Message.Chat.ID, true)
			return
		}
	case "OMST":
		if err := h.services.SetTimeZone(update.CallbackQuery.Message.Chat.ID, "ask_wakeup_at", 3); err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.CallbackQuery.Message.Chat.ID, true)
			return
		}
	case "KRAT":
		if err := h.services.SetTimeZone(update.CallbackQuery.Message.Chat.ID, "ask_wakeup_at", 4); err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.CallbackQuery.Message.Chat.ID, true)
			return
		}
	case "IRKT":
		if err := h.services.SetTimeZone(update.CallbackQuery.Message.Chat.ID, "ask_wakeup_at", 5); err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.CallbackQuery.Message.Chat.ID, true)
			return
		}
	case "YAKT":
		if err := h.services.SetTimeZone(update.CallbackQuery.Message.Chat.ID, "ask_wakeup_at", 6); err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.CallbackQuery.Message.Chat.ID, true)
			return
		}
	case "VLAT":
		if err := h.services.SetTimeZone(update.CallbackQuery.Message.Chat.ID, "ask_wakeup_at", 7); err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.CallbackQuery.Message.Chat.ID, true)
			return
		}
	case "MAGT":
		if err := h.services.SetTimeZone(update.CallbackQuery.Message.Chat.ID, "ask_wakeup_at", 8); err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.CallbackQuery.Message.Chat.ID, true)
			return
		}
	case "PETT":
		if err := h.services.SetTimeZone(update.CallbackQuery.Message.Chat.ID, "ask_wakeup_at", 9); err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.CallbackQuery.Message.Chat.ID, true)
			return
		}
	default:
		newErrorResponse(h, http.StatusInternalServerError, "SetTimeZone. Switch", update.CallbackQuery.Message.Chat.ID, true)
		return
	}
	resp := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, "В какое время вам удобнее всего получать напоминание о заполнении ежедневного опроса. Доступное время с 7 до 12 утра. Время укажите в формате HH:MM.\n\nЕсли же вам не нужны напоминания, то напишите: 'откажусь'")
	h.bot.Send(resp)
}
