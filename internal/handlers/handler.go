package bot

import (
	"context"
	"fmt"
	"net/http"
	"telegram-bot-sleep/internal/models"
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
	userStates, err := h.services.GetUserState(update.Message.From.ID)
	if err != nil {
		newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.Message.Chat.ID, true)
		return
	}

	if update.Message.Text == "Заполнить дневник сна" {
		if userStates != models.NilStage {
			newErrorResponse(h, http.StatusInternalServerError, "В данный момент вы не можете этим воспользоваться", update.Message.Chat.ID, true)
			return
		}
		h.selectingReportType(update)
	}

	switch userStates {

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
	}

	// default:
	// 	resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Я пока отвечаю только на команды. Попробуйте /help.")
	// 	h.bot.Send(resp)
	// }

}
