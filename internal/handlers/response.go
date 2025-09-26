package bot

import (
	"fmt"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/sirupsen/logrus"
)

// type errorResponse struct {
// 	Message string
// }

// type statusResponse struct {
// 	Status string
// }

func newErrorResponse(h *Handler, statusCode int, message string, chatId int64, flag bool) {
	logrus.Error(fmt.Sprintf("/--/ %s /--/ status_code: %d /--/ user_id: %d /--/", message, statusCode, chatId))
	if flag {
		resp := tgbotapi.NewMessage(chatId, "Ой-ой. Что-то пошло не так. Попробуйте это сделать позднее.\n\nКонтакт службы поддержки: @WOLKODAF2946")
		h.bot.Send(resp)
	}
}
