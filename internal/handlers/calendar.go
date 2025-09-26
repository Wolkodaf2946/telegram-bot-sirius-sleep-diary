package bot

import (
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"telegram-bot-sleep/internal/models"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func (h *Handler) handleCalendar(update *tgbotapi.Update) {
	msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, "За какую дату вы хотите ввести данные?")
	msg.ReplyMarkup = buildCalendar(2025, time.September)
	h.bot.Send(msg)
}

func (h *Handler) selectingReportType(update *tgbotapi.Update) {
	msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Заполнить анкету за...")

	var rows [][]tgbotapi.InlineKeyboardButton
	reportType := tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("предыдущую ночь", "night"),
		tgbotapi.NewInlineKeyboardButtonData("предыдущий день", "day"),
	)
	rows = append(rows, reportType)

	msg.ReplyMarkup = tgbotapi.NewRemoveKeyboard(true)
	msg.ReplyMarkup = tgbotapi.InlineKeyboardMarkup{InlineKeyboard: rows}
	if err := h.services.SetUserState(update.Message.From.ID, "1st stage of the report"); err != nil {
		newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.Message.Chat.ID, true)
		return
	}
	h.bot.Send(msg)
}

func buildCalendar(year int, month time.Month) tgbotapi.InlineKeyboardMarkup {
	firstDay := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
	daysInMonth := time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()

	// Получаем текущую дату для сравнения
	now := time.Now()
	currentYear, currentMonth, currentDay := now.Year(), now.Month(), now.Day()

	var rows [][]tgbotapi.InlineKeyboardButton

	// заголовок
	header := tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("<<<", fmt.Sprintf("prev_%d_%d", year, month)),
		tgbotapi.NewInlineKeyboardButtonData(firstDay.Format("January 2006"), "ignore"),
		tgbotapi.NewInlineKeyboardButtonData(">>>", fmt.Sprintf("next_%d_%d", year, month)),
	)
	rows = append(rows, header)

	// строка с днями недели (Пн–Вс)
	daysOfWeek := []string{"Пн", "Вт", "Ср", "Чт", "Пт", "Сб", "Вс"}
	var dowRow []tgbotapi.InlineKeyboardButton
	for _, d := range daysOfWeek {
		dowRow = append(dowRow, tgbotapi.NewInlineKeyboardButtonData(d, "ignore"))
	}
	rows = append(rows, dowRow)

	// определяем смещение первого дня
	weekday := int(firstDay.Weekday())
	if weekday == 0 { // воскресенье
		weekday = 7
	}

	var week []tgbotapi.InlineKeyboardButton
	for i := 1; i < weekday; i++ {
		week = append(week, tgbotapi.NewInlineKeyboardButtonData(" ", "ignore"))
	}

	for d := 1; d <= daysInMonth; d++ {
		date := time.Date(year, month, d, 0, 0, 0, 0, time.UTC)

		// Проверяем, является ли день будущим
		isFuture := false
		if year > currentYear {
			isFuture = true
		} else if year == currentYear && month > currentMonth {
			isFuture = true
		} else if year == currentYear && month == currentMonth && d > currentDay {
			isFuture = true
		}

		var btn tgbotapi.InlineKeyboardButton
		if isFuture {
			// Будущий день - отображаем как пробел и игнорируем нажатия
			btn = tgbotapi.NewInlineKeyboardButtonData(" ", "ignore")
		} else {
			// Прошедший или текущий день - активная кнопка
			btn = tgbotapi.NewInlineKeyboardButtonData(
				fmt.Sprintf("%d", d),
				date.Format("2006-01-02"),
			)
		}

		week = append(week, btn)

		if len(week) == 7 {
			rows = append(rows, week)
			week = []tgbotapi.InlineKeyboardButton{}
		}
	}

	if len(week) > 0 {
		for len(week) < 7 {
			week = append(week, tgbotapi.NewInlineKeyboardButtonData(" ", "ignore"))
		}
		rows = append(rows, week)
	}

	return tgbotapi.InlineKeyboardMarkup{InlineKeyboard: rows}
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

	if strings.HasPrefix(data, "prev_") || strings.HasPrefix(data, "next_") {
		parts := strings.Split(data, "_")
		if len(parts) != 3 {
			return
		}

		direction := parts[0] // prev или next
		year, err := strconv.Atoi(parts[1])
		if err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.CallbackQuery.Message.Chat.ID, true)
			return
		}
		monthInt, err := strconv.Atoi(parts[2])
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

	if data == "night" {
		if err := h.services.SetUserState(query.Message.Chat.ID, models.SecondNightStage); err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), query.Message.Chat.ID, true)
			return
		}
		h.handleCalendar(update)
	} else if data == "day" {
		if err := h.services.SetUserState(query.Message.Chat.ID, "2sd stage of the day report"); err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), query.Message.Chat.ID, true)
			return
		}
		h.handleCalendar(update)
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

		if state == "2sd stage of the night report" {
			if err := h.services.SetDateNightReport(update.CallbackQuery.Message.Chat.ID, data); err != nil {
				newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.CallbackQuery.Message.Chat.ID, true)
				return
			}
			resp := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, "Создался ночной отчёт за: "+data)
			h.bot.Send(resp)
			resp = tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, "Во сколько вы легли в постель? Укажите время в виде HH-MM")
			resp.ReplyMarkup = tgbotapi.NewRemoveKeyboard(true)
			h.bot.Send(resp)
			return
		} else if state == "2sd stage of the day report" {
			newErrorResponse(h, http.StatusInternalServerError, "it's still a stub.", update.CallbackQuery.Message.Chat.ID, true)
			return
		} else {
			newErrorResponse(h, http.StatusInternalServerError, "couldn't recognize what action the user is performing", update.CallbackQuery.Message.Chat.ID, true)
			return
		}

	}
}
