package service

import (
	"telegram-bot-sleep/internal/repository"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type ReportsService struct {
	repo repository.Reports
	bot  *tgbotapi.BotAPI
}

func NewReportsService(repo repository.Reports, bot *tgbotapi.BotAPI) *ReportsService {
	return &ReportsService{repo: repo, bot: bot}
}

//-----
func (r *ReportsService) GetUserState(userID int64) (string, error) {
	return r.repo.GetUserState(userID)
}

func (r *ReportsService) SetUserState(userID int64, state string) error {
	return r.repo.SetUserState(userID, state)
}
//-----

func (r *ReportsService) SetDateNightReport(userId int64, date string) error {
	newDateFormat, err := stringToTime(date)
	if err != nil {
		return err
	}
	return r.repo.SetDateNightReport(userId, newDateFormat)
}

//-----

func (r *ReportsService) SetIntoBedNightReport(update *tgbotapi.Update) error {
	date, err := r.repo.GetDateLastNightReport(update.Message.From.ID)
	if err != nil {
		return err
	}
	timeIntoBed, err := createBedTimeSimple(date, update.Message.Text)
	if err != nil {
		return err
	}

	if err := r.repo.SetIntoBedNightReport(update.Message.From.ID ,timeIntoBed); err != nil {
		return err
	}
	return nil
}

//-----

func stringToTime(date string) (time.Time, error) {
    parsedTime, err := time.Parse("2006-01-02", date)
    if err != nil {
        return time.Time{}, nil
    }
	return parsedTime, nil
}

func createBedTimeSimple(dayIntoBed time.Time, intoBed string) (time.Time, error) {
    bedTime, err := time.Parse("15:04", intoBed)
    if err != nil {
        return time.Time{}, err
    }
    
    targetDay := dayIntoBed
    if bedTime.Hour() >= 15 {
        targetDay = dayIntoBed.AddDate(0, 0, -1)
    }
    
    return time.Date(
        targetDay.Year(),
        targetDay.Month(),
        targetDay.Day(),
        bedTime.Hour(),
        bedTime.Minute(),
        0, 0,
        targetDay.Location(),
    ), nil
}