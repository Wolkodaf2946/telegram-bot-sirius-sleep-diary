package bot

import (
	"fmt"
	"net/http"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func (h *Handler) handleCalendar(update *tgbotapi.Update, data string) {
	dates, err := h.services.GetDateCreateReports(update, data)
	if err != nil {
		newErrorResponse(h,
			http.StatusInternalServerError,
			err.Error(),
			update.CallbackQuery.Message.Chat.ID,
			true)
		return
	}

	msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, "За какую дату вы хотите ввести данные?")
	msg.ReplyMarkup = buildCalendar(time.Now().Year(), time.Now().Month(), dates, data)
	h.bot.Send(msg)
}

func (h *Handler) selectingReportType(update *tgbotapi.Update) {
	msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Заполнить отчёт за...")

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

func (h *Handler) selectingExportReportType(update *tgbotapi.Update) {
	msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Какие данные вы хотите экспортировать?")

	var rows [][]tgbotapi.InlineKeyboardButton
	reportType := tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("ночные отчёты", "export_night"),
		tgbotapi.NewInlineKeyboardButtonData("дневные отчёты", "export_day"),
	)
	rows = append(rows, reportType)

	reportType = tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("метрики", "export_metrics"),
	)
	rows = append(rows, reportType)

	msg.ReplyMarkup = tgbotapi.NewRemoveKeyboard(true)
	msg.ReplyMarkup = tgbotapi.InlineKeyboardMarkup{InlineKeyboard: rows}
	h.bot.Send(msg)
}

func buildCalendar(year int, month time.Month, dates []time.Time, data string) tgbotapi.InlineKeyboardMarkup {
	firstDay := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
	daysInMonth := time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()

	// Получаем текущую дату для сравнения
	now := time.Now()
	currentYear, currentMonth, currentDay := now.Year(), now.Month(), now.Day()

	// Создаем map для быстрого поиска дат из data
	dateMap := make(map[string]bool)
	for _, d := range dates {
		dateMap[d.Format("2006-01-02")] = true
	}

	var rows [][]tgbotapi.InlineKeyboardButton

	// заголовок - исправляем формат callback data
	header := tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("<<<", fmt.Sprintf("prev_%s_%d_%d", data, year, int(month))),
		tgbotapi.NewInlineKeyboardButtonData(firstDay.Format("January 2006"), "ignore"),
		tgbotapi.NewInlineKeyboardButtonData(">>>", fmt.Sprintf("next_%s_%d_%d", data, year, int(month))),
	)
	rows = append(rows, header)

	// остальной код функции остается без изменений...
	// строка с днями недели (Пн–Вс)
	daysOfWeek := []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}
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
		dateStr := date.Format("2006-01-02")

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

		// Проверяем, есть ли дата в слайсе data
		if dateMap[dateStr] {
			// Дата найдена в data - отображаем галочку и ставим "ignore"
			btn = tgbotapi.NewInlineKeyboardButtonData("✅", "ignore")
		} else if isFuture {
			// Будущий день - отображаем как пробел и игнорируем нажатия
			btn = tgbotapi.NewInlineKeyboardButtonData(" ", "ignore")
		} else {
			// Прошедший или текущий день - активная кнопка
			btn = tgbotapi.NewInlineKeyboardButtonData(
				fmt.Sprintf("%d", d),
				dateStr,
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
