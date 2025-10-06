package bot

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"telegram-bot-sleep/internal/models"
	"telegram-bot-sleep/internal/service"
	"time"
	"unicode"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/robfig/cron/v3"
	"github.com/sirupsen/logrus"
)

type Handler struct {
	services *service.Service
	bot      *tgbotapi.BotAPI
	cron     *cron.Cron
	jobs     map[int64]cron.EntryID
}

func NewHandler(services *service.Service, bot *tgbotapi.BotAPI) *Handler {
	userIDs, err := services.GetUserIds()
	if err != nil {
		panic(err)
	}
	for _, userId := range userIDs {
		resp := tgbotapi.NewMessage(int64(userId), "У бота только что вышло обновление!! Пропишите /start, чтобы загрузить новый функционал")
		bot.Send(resp)
		time.Sleep(100 * time.Millisecond)
	}
	return &Handler{services: services, bot: bot, cron: cron.New(cron.WithLocation(time.Local)), jobs: make(map[int64]cron.EntryID)}
}

func (h *Handler) Start(ctx context.Context) {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60
	updates := h.bot.GetUpdatesChan(u)
	h.CronStart()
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
				ok := h.handleRegistration(&update)
				if ok {
					timeZone, timing, err := h.services.GetUserTiming(update.Message.From.ID)
					if err != nil {
						newErrorResponse(h, http.StatusBadRequest, err.Error(), update.Message.Chat.ID, true)
						return
					}
					if timing != "Откажусь" && timing != "откажусь" {
						h.SetReminder(&update, timing, timeZone, "Доброе утро, пора заполнить ночной отчёт")
					}
				}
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
	case "cancel":
		h.handleCancel(update)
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
			resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Сейчас нельзя этим воспользоваться\n\nИспользуйте /cancel")
			h.bot.Send(resp)
			newErrorResponse(h, http.StatusBadRequest, "you can't use it now.", update.Message.Chat.ID, false)
			return
		}
		h.selectingReportType(update)
	}

	if IsFirstDigit(userStates) {
		h.fillReport(userStates, update)
	}

	if update.Message.Text == "Сделать экспорт отчётов" {
		if userStates != models.NilStage {
			resp := tgbotapi.NewMessage(update.Message.Chat.ID, "Сейчас нельзя этим воспользоваться")
			h.bot.Send(resp)
			newErrorResponse(h, http.StatusInternalServerError, "you can't use it now.", update.Message.Chat.ID, false)
			return
		}
		h.selectingExportReportType(update)
	}

}

func (h *Handler) handleCallbackQuery(update *tgbotapi.Update) {
	callback := tgbotapi.NewCallback(update.CallbackQuery.ID, "")
	if _, err := h.bot.Request(callback); err != nil {
		newErrorResponse(h, http.StatusInternalServerError, fmt.Sprintf("Ошибка ответа на callback: %s", err), update.CallbackQuery.Message.Chat.ID, true)
		return
	}

	query := update.CallbackQuery
	data := query.Data
	// если просто пустая кнопка-заглушка
	if data == "ignore" {
		return
	}

	// Обработка навигации по календарю (prev_ или next_)
	if strings.HasPrefix(data, "prev_") || strings.HasPrefix(data, "next_") {
		parts := strings.Split(data, "_")
		if len(parts) != 4 {
			newErrorResponse(h, http.StatusInternalServerError, "handleCallbackQuery. Split", update.CallbackQuery.Message.Chat.ID, true)
			return
		}

		direction := parts[0]  // prev или next
		reportType := parts[1] // day или night
		year, err := strconv.Atoi(parts[2])
		if err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.CallbackQuery.Message.Chat.ID, true)
			return
		}
		monthInt, err := strconv.Atoi(parts[3])
		if err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.CallbackQuery.Message.Chat.ID, true)
			return
		}
		month := time.Month(monthInt)

		// валидация для последнего месяца (наступил ли)
		now := time.Now().Month()

		// корректируем месяц
		switch direction {
		case "prev":
			nmonth := month - 1
			if nmonth == now {
				return
			}
			month--
			if month < time.January {
				month = time.December
				year--
			}
		case "next":
			if month == now {
				return
			}
			month++
			if month > time.December {
				month = time.January
				year++
			}
		}

		// Получаем актуальные даты для этого типа отчета
		dates, err := h.services.GetDateCreateReports(update, reportType)
		if err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.CallbackQuery.Message.Chat.ID, true)
			return
		}

		// строим новый календарь с актуальными данными
		markup := buildCalendar(year, month, dates, reportType)

		// обновляем сообщение
		edit := tgbotapi.NewEditMessageReplyMarkup(
			query.Message.Chat.ID,
			query.Message.MessageID,
			markup,
		)
		h.bot.Send(edit)

		return
	}

	if data == "night" {
		if err := h.services.SetUserState(query.Message.Chat.ID, models.SecondNightStage); err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), query.Message.Chat.ID, true)
			return
		}
		h.handleCalendar(update, data)
	} else if data == "day" {
		if err := h.services.SetUserState(query.Message.Chat.ID, models.SecondDayStage); err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), query.Message.Chat.ID, true)
			return
		}
		h.handleCalendar(update, data)
	}

	// если дата выбрана (например, 2025-09-23)
	matched, err := regexp.MatchString(`\d{4}-\d{2}-\d{2}`, data)
	if err != nil {
		newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.CallbackQuery.Message.Chat.ID, true)
		return
	}

	if matched {
		state, err := h.services.GetUserState(update.CallbackQuery.Message.Chat.ID)
		if err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.CallbackQuery.Message.Chat.ID, true)
			return
		}

		switch state {

		case models.SecondNightStage:

			if err := h.services.SetDateNightReport(update.CallbackQuery.Message.Chat.ID, data); err != nil {
				newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.CallbackQuery.Message.Chat.ID, true)
				return
			}
			resp := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, "Создался ночной отчёт за: "+data)
			h.bot.Send(resp)
			resp = tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, "Во сколько вы легли в постель? Укажите время в виде HH:MM")
			resp.ReplyMarkup = tgbotapi.NewRemoveKeyboard(true)
			h.bot.Send(resp)
			return

		case models.SecondDayStage:

			if err := h.services.SetDateDayReport(update.CallbackQuery.Message.Chat.ID, data); err != nil {
				newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.CallbackQuery.Message.Chat.ID, true)
				return
			}
			resp := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, "Создался дневной отчёт за: "+data)
			h.bot.Send(resp)
			resp = tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, "Был ли у вас дневной сон?")
			resp.ReplyMarkup = tgbotapi.NewRemoveKeyboard(true)
			h.bot.Send(resp)
			return

		default:
			newErrorResponse(h, http.StatusInternalServerError, "couldn't recognize what action the user is performing", update.CallbackQuery.Message.Chat.ID, true)
			return
		}
	}

	if data == "export_night" || data == "export_day" || data == "export_metrics" {
		h.SetFormatExport(update, data)
	}

	if strings.HasSuffix(data, "excel") {
		h.ExportInExcel(update, data)
	}

	if strings.HasSuffix(data, "csv") {
		h.ExportInCSV(update, data)
	}

	if strings.HasPrefix(data, "zone") {
		h.SetTimeZone(update, data)
	}

}

//---------------------------------------------------

func IsFirstDigit(s string) bool {
	if s == "" {
		return false
	}
	runes := []rune(s)
	firstChar := runes[0]

	if unicode.IsDigit(firstChar) {
		_, err := strconv.Atoi(string(firstChar))
		if err == nil {
			return true
		}
	}
	return false
}
