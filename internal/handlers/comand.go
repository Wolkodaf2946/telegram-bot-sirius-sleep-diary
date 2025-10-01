package bot

import (
	"fmt"
	"net/http"
	"telegram-bot-sleep/internal/models"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func (h *Handler) handleStart(update *tgbotapi.Update) {
	user, ok, err := h.services.GetTelegramById(update.Message.From.ID)
	if err != nil {
		newErrorResponse(h, http.StatusBadRequest, err.Error(), update.Message.Chat.ID, true)
		return
	}
	if ok {
		timeZone, timing, err := h.services.GetUserTiming(update.Message.From.ID)
		if err != nil {
			newErrorResponse(h, http.StatusBadRequest, err.Error(), update.Message.Chat.ID, true)
			return
		}
		if timing != "Откажусь" && timing != "откажусь" {
			h.SetReminder(update, timing, timeZone, "Доброе утро, пора заполнить ночной отчёт")
		}
		
		resp := tgbotapi.NewMessage(update.Message.Chat.ID, fmt.Sprintf("Рад приветствовать, %s! Регистрация уже пройдена\n\nСводка по всем командам - /help", user.Name))
		createKeyboard(&resp)

		h.bot.Send(resp)
		return
	}
	ok, err = h.services.GetTelegramByIdState(update.Message.From.ID)
	if err != nil {
		newErrorResponse(h, http.StatusBadRequest, err.Error(), update.Message.Chat.ID, true)
		return
	}
	if ok {
		resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Регистрация уже идёт")
		h.bot.Send(resp)
		return
	}

	if err := h.services.NewUser(update.Message.From.ID); err != nil {
		newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.Message.Chat.ID, true)
		return
	}
	resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Рад приветствовать! Как я могу к вам обращаться?")
	h.bot.Send(resp)
}

func (h *Handler) handleHelp(update *tgbotapi.Update) {
	resp := tgbotapi.NewMessage(update.Message.Chat.ID,
		"Доступные команды:\n/start — начать\n/help — помощь\n/delete_user — выйти и удалить свой профиль (все данные удаляются из базы данных)\n/cancel - при заполнении отчёта, позволяет откатиться на предыдущий вопрос")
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

func (h *Handler) handleCancel(update *tgbotapi.Update) {
	states, err := h.services.GetUserState(update.Message.From.ID)
	if err != nil {
		newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.Message.Chat.ID, true)
		return
	}
	switch states {

	case models.NilStage:
		resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Сейчас вы не выполняете действие, которое можно откатить")
		createKeyboard(&resp)
		h.bot.Send(resp)
		return

	case models.FirstStage:

		resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Перед тем, как это выполнить, выберите тип отчёта")
		h.bot.Send(resp)
		return

	case models.SecondNightStage:

		if err := h.services.SetUserState(update.Message.From.ID, models.NilStage); err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.Message.Chat.ID, true)
			return
		}

		resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Действие по заполнению отчёта отменено")
		createKeyboard(&resp)
		h.bot.Send(resp)
		return

	case models.ThirdNightStage:

		if err := h.services.SetUserState(update.Message.From.ID, models.NilStage); err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.Message.Chat.ID, true)
			return
		}
		if err := h.services.DeleteLastReport(update.Message.From.ID, "night"); err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.Message.Chat.ID, true)
			return
		}
		h.selectingReportType(update)
		return

	case models.FourthNightStage:

		if err := h.services.SetUserState(update.Message.From.ID, models.ThirdNightStage); err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.Message.Chat.ID, true)
			return
		}
		resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Во сколько вы легли в постель? Укажите время в виде HH:MM")
		resp.ReplyMarkup = tgbotapi.NewRemoveKeyboard(true)
		h.bot.Send(resp)
		return

	case models.FifthNightStage:

		if err := h.services.SetUserState(update.Message.From.ID, models.FourthNightStage); err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.Message.Chat.ID, true)
			return
		}
		resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Во сколько примерно заснули? Укажите время в виде HH:MM")
		resp.ReplyMarkup = tgbotapi.NewRemoveKeyboard(true)
		h.bot.Send(resp)
		return

	case models.SixthNightStage:

		if err := h.services.SetUserState(update.Message.From.ID, models.FifthDayStage); err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.Message.Chat.ID, true)
			return
		}
		resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Сколько раз за ночь вы просыпались?")
		resp.ReplyMarkup = tgbotapi.NewRemoveKeyboard(true)
		h.bot.Send(resp)
		return

	case models.SeventhNightStage:

		if err := h.services.SetUserState(update.Message.From.ID, models.SixthNightStage); err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.Message.Chat.ID, true)
			return
		}
		resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Сколько примерно минут (суммарно) вы бодрствовали во время ночных пробуждений? Укажите число минут")
		resp.ReplyMarkup = tgbotapi.NewRemoveKeyboard(true)
		h.bot.Send(resp)
		return

	case models.EighthNightStage:

		if err := h.services.SetUserState(update.Message.From.ID, models.SeventhNightStage); err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.Message.Chat.ID, true)
			return
		}
		resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Во сколько окончательно проснулись? Укажите время в виде HH:MM")
		resp.ReplyMarkup = tgbotapi.NewRemoveKeyboard(true)
		h.bot.Send(resp)
		return

	case models.NinthNightStage:

		if err := h.services.SetUserState(update.Message.From.ID, models.EighthNightStage); err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.Message.Chat.ID, true)
			return
		}
		resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Во сколько встали с постели? Укажите время в виде HH:MM")
		resp.ReplyMarkup = tgbotapi.NewRemoveKeyboard(true)
		h.bot.Send(resp)
		return

	case models.SecondDayStage:

		if err := h.services.SetUserState(update.Message.From.ID, models.NilStage); err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.Message.Chat.ID, true)
			return
		}

		resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Действие по заполнению отчёта отменено")
		createKeyboard(&resp)
		h.bot.Send(resp)
		return

	case models.ThirdDayStage:

		if err := h.services.SetUserState(update.Message.From.ID, models.NilStage); err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.Message.Chat.ID, true)
			return
		}
		if err := h.services.DeleteLastReport(update.Message.From.ID, "day"); err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.Message.Chat.ID, true)
			return
		}
		h.selectingReportType(update)
		return

	case models.FourthDayStage:

		if err := h.services.SetUserState(update.Message.From.ID, models.ThirdDayStage); err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.Message.Chat.ID, true)
			return
		}
		resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Был ли у вас дневной сон?")
		resp.ReplyMarkup = tgbotapi.NewRemoveKeyboard(true)
		h.bot.Send(resp)
		return

	case models.FifthDayStage:

		if err := h.services.SetUserState(update.Message.From.ID, models.FourthDayStage); err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.Message.Chat.ID, true)
			return
		}
		resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Напишите время начала дневного сна в виде HH-MM")
		resp.ReplyMarkup = tgbotapi.NewRemoveKeyboard(true)
		h.bot.Send(resp)
		return

	case models.SixthDayStage:

		if err := h.services.SetUserState(update.Message.From.ID, models.FifthDayStage); err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.Message.Chat.ID, true)
			return
		}
		resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Напишите длительность дневного сна в минутах")
		resp.ReplyMarkup = tgbotapi.NewRemoveKeyboard(true)
		h.bot.Send(resp)
		return

	case models.SeventhDayStage:

		if err := h.services.SetUserState(update.Message.From.ID, models.SixthDayStage); err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.Message.Chat.ID, true)
			return
		}
		resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Опишите вашу физическую активность в указанный день (длительность, интенсивность)")
		resp.ReplyMarkup = tgbotapi.NewRemoveKeyboard(true)
		h.bot.Send(resp)
		return

	case models.EighthDayStage:

		if err := h.services.SetUserState(update.Message.From.ID, models.SeventhDayStage); err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.Message.Chat.ID, true)
			return
		}
		resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Употребляли ли вы кофеин после полудня в указанный день?")
		resp.ReplyMarkup = tgbotapi.NewRemoveKeyboard(true)
		h.bot.Send(resp)
		return

	case models.NinthDayStage:

		if err := h.services.SetUserState(update.Message.From.ID, models.EighthDayStage); err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.Message.Chat.ID, true)
			return
		}
		resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Сколько раз вы употребляли кофеин после полудня?")
		resp.ReplyMarkup = tgbotapi.NewRemoveKeyboard(true)
		h.bot.Send(resp)
		return

	}
}

//-------------

func createKeyboard(resp *tgbotapi.MessageConfig) {
	resp.ReplyMarkup = tgbotapi.NewReplyKeyboard(
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("Заполнить дневник сна"),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("Сделать экспорт отчётов"),
		),
	)
}
