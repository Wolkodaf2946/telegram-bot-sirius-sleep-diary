package bot

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func (h *Handler) CronStart() {
	h.cron.Start()
}

func (h *Handler) SetReminder(update *tgbotapi.Update, timeStr string, timeZone int, text string) {
	parts := strings.Split(timeStr, ":")
	if len(parts) != 2 {
		newErrorResponse(h, http.StatusInternalServerError, "SetReminder. Split", update.Message.Chat.ID, true)
		return
	}

	hour, err := strconv.Atoi(parts[0])
	if err != nil {
		newErrorResponse(h, http.StatusInternalServerError, "couldn't parse the time", update.Message.Chat.ID, true)
		return
	}

	minute, err := strconv.Atoi(parts[1])
	if err != nil {
		newErrorResponse(h, http.StatusInternalServerError, "couldn't parse the time", update.Message.Chat.ID, true)
		return
	}
	spec := fmt.Sprintf("%d %d * * *", minute, hour-timeZone-3) // 3 - hardcode (server time)

	if id, ok := h.jobs[update.Message.From.ID]; ok {
		h.cron.Remove(id)
	}

	entryID, err := h.cron.AddFunc(spec, func() {
		msg := tgbotapi.NewMessage(update.Message.From.ID, text)
		h.bot.Send(msg)
	})
	if err != nil {
		newErrorResponse(h, http.StatusInternalServerError, fmt.Sprintf("error sending notification: %s", err.Error()), update.Message.Chat.ID, true)
		return
	}

	h.jobs[update.Message.From.ID] = entryID
}
