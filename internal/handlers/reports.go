package bot

import (
	"fmt"
	"net/http"
	"telegram-bot-sleep/internal/models"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func (h *Handler) fillReport(userStates string, update *tgbotapi.Update) {
	switch userStates {

	//-------NIGHT-REPORTS------------

	case models.ThirdNightStage:

		if err := h.services.SetIntoBedNightReport(update); err != nil {
			if err.Error() == "the time you specified could not be recognized" {
				resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Указанное вами время не удалось распознать")
				h.bot.Send(resp)
				newErrorResponse(h, http.StatusBadRequest, err.Error(), update.Message.Chat.ID, false)
				return
			}
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.Message.Chat.ID, true)
			return
		}
		resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Во сколько примерно заснули? Укажите время в виде HH:MM")
		h.bot.Send(resp)
		return

	case models.FourthNightStage:

		if err := h.services.SetFallAsleep(update); err != nil {
			if err.Error() == "the time you specified could not be recognized" {
				resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Указанное вами время не удалось распознать")
				h.bot.Send(resp)
				newErrorResponse(h, http.StatusBadRequest, err.Error(), update.Message.Chat.ID, false)
				return
			} else if err.Error() == "the set time cannot be set" {
				resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Указанное вами время не может быть установлено. Введите другое")
				h.bot.Send(resp)
				newErrorResponse(h, http.StatusBadRequest, err.Error(), update.Message.Chat.ID, false)
				return
			}
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.Message.Chat.ID, true)
			return
		}
		resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Сколько раз за ночь вы просыпались?")
		h.bot.Send(resp)
		return

	case models.FifthNightStage:

		quantity, err := h.services.SetNightAwakenings(update)
		if err != nil {
			if err.Error() == "it is impossible to recognize the number of night awakenings" || err.Error() == "incorrect number entered" {
				resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Введено некорректное число")
				h.bot.Send(resp)
				newErrorResponse(h, http.StatusBadRequest, err.Error(), update.Message.Chat.ID, false)
				return
			}
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.Message.Chat.ID, true)
			return
		}
		if quantity == 0 {
			resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Во сколько окончательно проснулись? Укажите время в виде HH-MM")
			h.bot.Send(resp)
			return
		} else {
			resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Сколько примерно минут (суммарно) вы бодрствовали во время ночных пробуждений? Укажите число минут")
			h.bot.Send(resp)
			return
		}

	case models.SixthNightStage:

		if err := h.services.SetStayingAwake(update); err != nil {
			if err.Error() == "it is impossible to recognize the number of minutes of nighttime awakenings" || err.Error() == "incorrect number entered" {
				resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Введено некорректное число")
				h.bot.Send(resp)
				newErrorResponse(h, http.StatusBadRequest, err.Error(), update.Message.Chat.ID, false)
				return
			}
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.Message.Chat.ID, true)
			return
		}
		resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Во сколько окончательно проснулись? Укажите время в виде HH:MM")
		h.bot.Send(resp)
		return

	case models.SeventhNightStage:

		if err := h.services.SetNightWokeUp(update); err != nil {
			if err.Error() == "the time you specified could not be recognized" {
				resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Указанное вами время не удалось распознать")
				h.bot.Send(resp)
				newErrorResponse(h, http.StatusBadRequest, err.Error(), update.Message.Chat.ID, false)
				return
			} else if err.Error() == "the set time cannot be set" {
				resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Указанное вами время не может быть установлено. Введите другое")
				h.bot.Send(resp)
				newErrorResponse(h, http.StatusBadRequest, err.Error(), update.Message.Chat.ID, false)
				return
			}
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.Message.Chat.ID, true)
			return
		}
		resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Во сколько встали с постели? Укажите время в виде HH:MM")
		h.bot.Send(resp)
		return

	case models.EighthNightStage:

		if err := h.services.SetNightOutBed(update); err != nil {
			if err.Error() == "the time you specified could not be recognized" {
				resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Указанное вами время не удалось распознать")
				h.bot.Send(resp)
				newErrorResponse(h, http.StatusBadRequest, err.Error(), update.Message.Chat.ID, false)
				return
			} else if err.Error() == "the set time cannot be set" {
				resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Указанное вами время не может быть установлено. Введите другое")
				h.bot.Send(resp)
				newErrorResponse(h, http.StatusBadRequest, err.Error(), update.Message.Chat.ID, false)
				return
			}
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.Message.Chat.ID, true)
			return
		}
		resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Как оцениваете качество сна? (от 1 до 10)")
		h.bot.Send(resp)
		return

	case models.NinthNightStage:
		date, err := h.services.SetNightPoints(update)
		if err != nil {
			if err.Error() == "it is impossible to recognize the sleep score" || err.Error() == "incorrect number entered" {
				resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Введено некорректное число")
				h.bot.Send(resp)
				newErrorResponse(h, http.StatusBadRequest, err.Error(), update.Message.Chat.ID, false)
				return
			}
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.Message.Chat.ID, true)
			return
		}
		resp := tgbotapi.NewMessage(update.Message.Chat.ID, fmt.Sprintf("Отлично! Ночной отчёт за %s заполнен", date))
		createKeyboard(&resp)
		h.bot.Send(resp)
		return

		//-------DAY-REPORTS------------

	case models.ThirdDayStage:

		flag, err := h.services.SetDaySleep(update)
		if err != nil {
			if err.Error() == "it is impossible to recognize the answer" {
				resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Невозможно распознать ответ")
				h.bot.Send(resp)
				newErrorResponse(h, http.StatusBadRequest, err.Error(), update.Message.Chat.ID, false)
				return
			}
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.Message.Chat.ID, true)
			return
		}
		if flag {
			resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Напишите время начала дневного сна в виде HH-MM")
			h.bot.Send(resp)
			return
		} else {
			resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Опишите вашу физическую активность в указанный день (длительность, интенсивность)")
			h.bot.Send(resp)
			return
		}

	case models.FourthDayStage:

		if err := h.services.SetBeginSleep(update); err != nil {
			if err.Error() == "the time you specified could not be recognized" {
				resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Указанное вами время не удалось распознать")
				h.bot.Send(resp)
				newErrorResponse(h, http.StatusBadRequest, err.Error(), update.Message.Chat.ID, false)
				return
			}
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.Message.Chat.ID, true)
			return
		}
		resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Напишите длительность дневного сна в минутах")
		h.bot.Send(resp)
		return

	case models.FifthDayStage:

		if err := h.services.SetDurationSleep(update); err != nil {
			if err.Error() == "it is impossible to recognize the sleep score" {
				resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Введено некорректное число")
				h.bot.Send(resp)
				newErrorResponse(h, http.StatusBadRequest, err.Error(), update.Message.Chat.ID, false)
				return
			}
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.Message.Chat.ID, true)
			return
		}
		resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Опишите вашу физическую активность в указанный день (длительность, интенсивность)")
		h.bot.Send(resp)
		return

	case models.SixthDayStage:

		if err := h.services.SetPhysicalActivity(update); err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.Message.Chat.ID, true)
			return
		}

		resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Употребляли ли вы кофеин после полудня в указанный день?")
		h.bot.Send(resp)
		return

	case models.SeventhDayStage:
		date, ok, err := h.services.SetDrinkCaffein(update)
		if err != nil {
			if err.Error() == "it is impossible to recognize the answer" {
				resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Невозможно распознать ответ")
				h.bot.Send(resp)
				newErrorResponse(h, http.StatusBadRequest, err.Error(), update.Message.Chat.ID, false)
				return
			}
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.Message.Chat.ID, true)
			return
		}
		if ok {
			resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Сколько раз?")
			h.bot.Send(resp)
			return
		} else {
			resp := tgbotapi.NewMessage(update.Message.Chat.ID, fmt.Sprintf("Отлично! Дневной отчёт за %s заполнен", date))
			createKeyboard(&resp)
			h.bot.Send(resp)
			return
		}

	case models.EighthDayStage:

		if err := h.services.SetQuantityCaffein(update); err != nil {
			if err.Error() == "it is impossible to determine the amount of caffeine intake" || err.Error() == "incorrect number entered" {
				resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Введено некорректное число")
				h.bot.Send(resp)
				newErrorResponse(h, http.StatusBadRequest, err.Error(), update.Message.Chat.ID, false)
				return
			}
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.Message.Chat.ID, true)
			return
		}
		resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Укажите время последнего приёма в виде HH-MM")
		h.bot.Send(resp)
		return

	case models.NinthDayStage:
		date, err := h.services.SetLastAppointment(update)
		if err != nil {
			if err.Error() == "the time you specified could not be recognized" {
				resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Указанное вами время не удалось распознать")
				h.bot.Send(resp)
				newErrorResponse(h, http.StatusBadRequest, err.Error(), update.Message.Chat.ID, false)
				return
			}
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.Message.Chat.ID, true)
			return
		}
		resp := tgbotapi.NewMessage(update.Message.Chat.ID, fmt.Sprintf("Отлично! Дневной отчёт за %s заполнен", date))
		createKeyboard(&resp)
		h.bot.Send(resp)
		return

	default:
		resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Я запутался")
		h.bot.Send(resp)
	}

}
