package bot

import (
	"fmt"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func (h *Handler) handleCalendar(update *tgbotapi.Update) {
	msg := tgbotapi.NewMessage(update.Message.Chat.ID, "За какой день вы хотите ввести данные?")
	msg.ReplyMarkup = buildCalendar(2025, time.September)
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
