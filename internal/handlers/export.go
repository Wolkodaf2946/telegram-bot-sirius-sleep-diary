package bot

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"telegram-bot-sleep/internal/models"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	excelize "github.com/xuri/excelize/v2"
)

func (h *Handler) SetFormatExport(update *tgbotapi.Update, data string) {
	msg := tgbotapi.NewMessage(update.CallbackQuery.Message.Chat.ID, "В каком формате вы хотите сделать экспорт?")

	var rows [][]tgbotapi.InlineKeyboardButton
	reportType := tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("Excel", fmt.Sprintf("%s_excel", data)),
		tgbotapi.NewInlineKeyboardButtonData("CSV", fmt.Sprintf("%s_csv", data)),
	)
	rows = append(rows, reportType)

	msg.ReplyMarkup = tgbotapi.NewRemoveKeyboard(true)
	msg.ReplyMarkup = tgbotapi.InlineKeyboardMarkup{InlineKeyboard: rows}
	h.bot.Send(msg)
}

func (h *Handler) ExportInExcel(update *tgbotapi.Update, data string) {

	parts := strings.Split(data, "_")
	if len(parts) != 3 {
		newErrorResponse(h, http.StatusInternalServerError, "ExportInExcel. Split", update.CallbackQuery.Message.Chat.ID, true)
		return
	}

	switch parts[1] {
	case "night":
		reports, err := h.services.GetAllNightReports(update)
		if err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.CallbackQuery.Message.Chat.ID, true)
			return
		}

		datas := [][]string{
			{"Дата", "В постель", "Начало сна", "Число ночных пробуждений", "Общее время бодрствования ночью (в минутах)", "Конец сна", "Из постели", "Оценка сна"},
		}

		for _, val := range reports {
			datas = append(datas, []string{
				val.Date_report.Format("2006-01-02"),
				val.Into_bed.Format("15:04"),
				val.Fall_asleep.Format("15:04"),
				strconv.Itoa(val.Night_awakenings),
				strconv.Itoa(val.Staying_awake),
				val.Woke_up.Format("15:04"),
				val.Out_bed.Format("15:04"),
				strconv.Itoa(val.Sleep_quality),
			})
		}

		name, err := h.services.GetUserName(update.CallbackQuery.Message.Chat.ID)
		if err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.CallbackQuery.Message.Chat.ID, true)
			return
		}

		doc, err := writeFile(update, datas, fmt.Sprintf("%s night-reports", name), "xlsx")
		if err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.CallbackQuery.Message.Chat.ID, true)
			return
		}

		if _, err := h.bot.Send(doc); err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.CallbackQuery.Message.Chat.ID, true)
			return
		}

	case "day":
		reports, err := h.services.GetAllDayReports(update)
		if err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.CallbackQuery.Message.Chat.ID, true)
			return
		}

		datas := [][]string{
			{"Дата", "Был ли дневной сон", "Начало дневного сна", "Длительность дневного сна (в минутах)", "Физическая активность", "Употреблялся ли кофеин после полудня", "Сколько раз употреблялся кофеин", "Время последнего приёма кофеина"},
		}

		for _, val := range reports {
			datas = append(datas, getCorrectReports(val))
		}

		name, err := h.services.GetUserName(update.CallbackQuery.Message.Chat.ID)
		if err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.CallbackQuery.Message.Chat.ID, true)
			return
		}

		doc, err := writeFile(update, datas, fmt.Sprintf("%s day-reports", name), "xlsx")
		if err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.CallbackQuery.Message.Chat.ID, true)
			return
		}

		if _, err := h.bot.Send(doc); err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.CallbackQuery.Message.Chat.ID, true)
			return
		}
	case "metrics":
		metrics, err := h.services.GetAllMetrics(update)
		if err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.CallbackQuery.Message.Chat.ID, true)
			return
		}

		datas := [][]string{
			{"Дата", "TIB", "SOL", "NA", "WASO", "TST", "SE"},
		}

		for _, val := range metrics {
			datas = append(datas, []string{
				val.Date.Format("2006-01-02"),
				strconv.Itoa(val.TIB),
				strconv.Itoa(val.SOL),
				strconv.Itoa(val.NA),
				strconv.Itoa(val.WASO),
				strconv.Itoa(val.TST),
				fmt.Sprintf("%s%%", strconv.FormatFloat(val.SE, 'f', 1, 64)),
			})
		}

		name, err := h.services.GetUserName(update.CallbackQuery.Message.Chat.ID)
		if err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.CallbackQuery.Message.Chat.ID, true)
			return
		}

		doc, err := writeFile(update, datas, fmt.Sprintf("%s metrics", name), "xlsx")
		if err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.CallbackQuery.Message.Chat.ID, true)
			return
		}

		if _, err := h.bot.Send(doc); err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.CallbackQuery.Message.Chat.ID, true)
			return
		}
	}
}

func (h *Handler) ExportInCSV(update *tgbotapi.Update, data string) {

	parts := strings.Split(data, "_")
	if len(parts) != 3 {
		newErrorResponse(h, http.StatusInternalServerError, "ExportInCSV. Split", update.CallbackQuery.Message.Chat.ID, true)
		return
	}

	switch parts[1] {
	case "night":
		reports, err := h.services.GetAllNightReports(update)
		if err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.CallbackQuery.Message.Chat.ID, true)
			return
		}

		datas := [][]string{
			{"Дата", "В постель", "Начало сна", "Число ночных пробуждений", "Общее время бодрствования ночью (в минутах)", "Конец сна", "Из постели", "Оценка сна"},
		}

		for _, val := range reports {
			datas = append(datas, []string{
				val.Date_report.Format("2006-01-02"),
				val.Into_bed.Format("15:04"),
				val.Fall_asleep.Format("15:04"),
				strconv.Itoa(val.Night_awakenings),
				strconv.Itoa(val.Staying_awake),
				val.Woke_up.Format("15:04"),
				val.Out_bed.Format("15:04"),
				strconv.Itoa(val.Sleep_quality),
			})
		}

		name, err := h.services.GetUserName(update.CallbackQuery.Message.Chat.ID)
		if err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.CallbackQuery.Message.Chat.ID, true)
			return
		}

		doc, err := writeFile(update, datas, fmt.Sprintf("%s night-reports", name), "csv")
		if err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.CallbackQuery.Message.Chat.ID, true)
			return
		}

		if _, err := h.bot.Send(doc); err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.CallbackQuery.Message.Chat.ID, true)
			return
		}

	case "day":
		reports, err := h.services.GetAllDayReports(update)
		if err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.CallbackQuery.Message.Chat.ID, true)
			return
		}

		datas := [][]string{
			{"Дата", "Был ли дневной сон", "Начало дневного сна", "Длительность дневного сна (в минутах)", "Физическая активность", "Употреблялся ли кофеин после полудня", "Сколько раз употреблялся кофеин", "Время последнего приёма кофеина"},
		}

		for _, val := range reports {
			datas = append(datas, getCorrectReports(val))
		}

		name, err := h.services.GetUserName(update.CallbackQuery.Message.Chat.ID)
		if err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.CallbackQuery.Message.Chat.ID, true)
			return
		}

		doc, err := writeFile(update, datas, fmt.Sprintf("%s day-reports", name), "csv")
		if err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.CallbackQuery.Message.Chat.ID, true)
			return
		}

		if _, err := h.bot.Send(doc); err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.CallbackQuery.Message.Chat.ID, true)
			return
		}
	case "metrics":
		metrics, err := h.services.GetAllMetrics(update)
		if err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.CallbackQuery.Message.Chat.ID, true)
			return
		}

		datas := [][]string{
			{"Дата", "TIB", "SOL", "NA", "WASO", "TST", "SE"},
		}

		for _, val := range metrics {
			datas = append(datas, []string{
				val.Date.Format("2006-01-02"),
				strconv.Itoa(val.TIB),
				strconv.Itoa(val.SOL),
				strconv.Itoa(val.NA),
				strconv.Itoa(val.WASO),
				strconv.Itoa(val.TST),
				fmt.Sprintf("%s%%", strconv.FormatFloat(val.SE, 'f', 1, 64)),
			})
		}

		name, err := h.services.GetUserName(update.CallbackQuery.Message.Chat.ID)
		if err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.CallbackQuery.Message.Chat.ID, true)
			return
		}

		doc, err := writeFile(update, datas, fmt.Sprintf("%s metrics", name), "csv")
		if err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.CallbackQuery.Message.Chat.ID, true)
			return
		}

		if _, err := h.bot.Send(doc); err != nil {
			newErrorResponse(h, http.StatusInternalServerError, err.Error(), update.CallbackQuery.Message.Chat.ID, true)
			return
		}
	}
}

func getCorrectReports(report models.DayReport) []string {
	var record []string
	record = append(record, report.Date_report.Format("2006-01-02"))

	if !report.Day_sleep {
		record = append(record, "Дневного сна не было", "Дневного сна не было", "Дневного сна не было")
	} else {
		record = append(record,
			"Дневной сон был",
			report.Begin_sleep.Format("2006-01-02 15:04"),
			strconv.Itoa(report.Duration_sleep),
		)
	}
	record = append(record, report.Physical_activity)
	if !report.Drink_caffeine {
		record = append(record, "Кофеин не принимался", "Кофеин не принимался", "Кофеин не принимался")
	} else {
		record = append(record,
			"Кофеин принимался",
			strconv.Itoa(report.Quantity_caffein),
			report.Last_appointment.Format("2006-01-02 15:04"),
		)
	}
	return record
}

func writeFile(update *tgbotapi.Update, datas [][]string, fileName, format string) (tgbotapi.DocumentConfig, error) {
	var fileBytes []byte

	switch format {
	case "csv":
		var b bytes.Buffer
		writer := csv.NewWriter(&b)
		for _, record := range datas {
			if err := writer.Write(record); err != nil {
				return tgbotapi.DocumentConfig{}, err
			}
		}
		writer.Flush()
		if err := writer.Error(); err != nil {
			return tgbotapi.DocumentConfig{}, err
		}
		fileBytes = b.Bytes()

	case "xlsx":
		f := excelize.NewFile()
		sheet := f.GetSheetName(0)

		for i, row := range datas {
			for j, cell := range row {
				cellRef, _ := excelize.CoordinatesToCellName(j+1, i+1)
				if err := f.SetCellValue(sheet, cellRef, cell); err != nil {
					return tgbotapi.DocumentConfig{}, err
				}
			}
		}

		var b bytes.Buffer
		if err := f.Write(&b); err != nil {
			return tgbotapi.DocumentConfig{}, err
		}
		fileBytes = b.Bytes()

	default:
		return tgbotapi.DocumentConfig{}, fmt.Errorf("unsupported format: %s", format)
	}

	// Формируем документ для отправки в TG
	doc := tgbotapi.NewDocument(update.CallbackQuery.Message.Chat.ID, tgbotapi.FileBytes{
		Name:  fmt.Sprintf("%s.%s", fileName, format),
		Bytes: fileBytes,
	})

	return doc, nil
}
