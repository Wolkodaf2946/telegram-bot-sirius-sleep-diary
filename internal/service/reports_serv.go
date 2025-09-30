package service

import (
	"fmt"
	"strconv"
	"telegram-bot-sleep/internal/models"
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

// -----
func (r *ReportsService) GetUserState(userID int64) (string, error) {
	return r.repo.GetUserState(userID)
}

func (r *ReportsService) SetUserState(userID int64, state string) error {
	return r.repo.SetUserState(userID, state)
}

func (r *ReportsService) GetDateCreateReports(update *tgbotapi.Update, data string) ([]time.Time, error) {
	switch data {
	case "day":
		return r.repo.GetDateCreateDaysReports(update.CallbackQuery.Message.Chat.ID)
	case "night":
		return r.repo.GetDateCreateNightsReports(update.CallbackQuery.Message.Chat.ID)
	default:
		return []time.Time{}, fmt.Errorf("invalid data")
	}
}

func (r *ReportsService) DeleteLastReport(userId int64, format string) error {
	return r.repo.DeleteLastReport(userId, format)
}

//---------------------------------------------------------------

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

	if err := r.repo.SetIntoBedNightReport(update.Message.From.ID, timeIntoBed, date); err != nil {
		return err
	}
	return nil
}

//-----

func (r *ReportsService) SetFallAsleep(update *tgbotapi.Update) error {
	date, err := r.repo.GetDateLastNightReport(update.Message.From.ID)
	if err != nil {
		return err
	}
	timeFallAsleep, err := createBedTimeSimple(date, update.Message.Text)
	if err != nil {
		return err
	}

	intoBed, err := r.repo.GetTimeIntoBed(update.Message.From.ID, date)
	if err != nil {
		return err
	}

	if intoBed.After(timeFallAsleep) {
		return fmt.Errorf("the set time cannot be set")
	}

	if err := r.repo.SetFallAsleep(update.Message.From.ID, timeFallAsleep, date); err != nil {
		return err
	}
	return nil
}

//-----

func (r *ReportsService) SetNightAwakenings(update *tgbotapi.Update) (int, error) {
	date, err := r.repo.GetDateLastNightReport(update.Message.From.ID)
	if err != nil {
		return -1, err
	}

	count, err := strconv.Atoi(update.Message.Text)
	if err != nil {
		return -1, fmt.Errorf("it is impossible to recognize the number of night awakenings")
	}
	if count < 0 || count > 15 {
		return -1, fmt.Errorf("incorrect number entered")
	}
	if err := r.repo.SetNightAwakenings(update.Message.From.ID, count, date); err != nil {
		return -1, err
	}
	return count, nil
}

//-----

func (r *ReportsService) SetStayingAwake(update *tgbotapi.Update) error {
	date, err := r.repo.GetDateLastNightReport(update.Message.From.ID)
	if err != nil {
		return err
	}

	count, err := strconv.Atoi(update.Message.Text)
	if err != nil {
		return fmt.Errorf("it is impossible to recognize the number of minutes of nighttime awakenings")
	}
	if count < 1 || count > 1440 {
		return fmt.Errorf("incorrect number entered")
	}

	if err := r.repo.SetStayingAwake(update.Message.From.ID, count, date); err != nil {
		return err
	}
	return nil
}

func (r *ReportsService) SetNightWokeUp(update *tgbotapi.Update) error {
	date, err := r.repo.GetDateLastNightReport(update.Message.From.ID)
	if err != nil {
		return err
	}
	timeWokeUp, err := createBedTimeSimple(date, update.Message.Text)
	if err != nil {
		return err
	}

	fallAsleep, err := r.repo.GetTimeFallAsleep(update.Message.From.ID, date)
	if err != nil {
		return err
	}

	if fallAsleep.After(timeWokeUp) {
		return fmt.Errorf("the set time cannot be set")
	}

	if err := r.repo.SetNightWokeUp(update.Message.From.ID, timeWokeUp, date); err != nil {
		return err
	}
	return nil
}

func (r *ReportsService) SetNightOutBed(update *tgbotapi.Update) error {
	date, err := r.repo.GetDateLastNightReport(update.Message.From.ID)
	if err != nil {
		return err
	}
	timeOutBed, err := createBedTimeSimple(date, update.Message.Text)
	if err != nil {
		return err
	}

	timeWokeUp, err := r.repo.GetTimeWokeUp(update.Message.From.ID, date)
	if err != nil {
		return err
	}

	if timeWokeUp.After(timeOutBed) {
		return fmt.Errorf("the set time cannot be set")
	}

	if err := r.repo.SetNightOutBed(update.Message.From.ID, timeOutBed, date); err != nil {
		return err
	}
	return nil
}

func (r *ReportsService) SetNightPoints(update *tgbotapi.Update) (string, error) {
	date, err := r.repo.GetDateLastNightReport(update.Message.From.ID)
	if err != nil {
		return "", err
	}

	count, err := strconv.Atoi(update.Message.Text)
	if err != nil {
		return "", fmt.Errorf("it is impossible to recognize the sleep score")
	}

	if count < 0 || count > 10 {
		return "", fmt.Errorf("incorrect number entered")
	}

	if err := r.repo.SetNightPoints(update.Message.From.ID, count, date); err != nil {
		return "", err
	}

	if err := r.repo.CreateNightReport(update.Message.From.ID, date); err != nil {
		return "", err
	}
	return date.Format("2006-01-02"), nil
}

//---------------------------------------------------------------

func (r *ReportsService) SetDateDayReport(userId int64, date string) error {
	newDateFormat, err := stringToTime(date)
	if err != nil {
		return err
	}
	return r.repo.SetDateDayReport(userId, newDateFormat)
}

//-----

func (r *ReportsService) SetDaySleep(update *tgbotapi.Update) (bool, error) {
	date, err := r.repo.GetDateLastDayReport(update.Message.From.ID)
	if err != nil {
		return false, err
	}

	switch update.Message.Text {
	case "Да", "да", "Yes", "yes":
		return r.repo.SetDaySleep(update.Message.From.ID, true, date)
	case "Нет", "нет", "No", "no":
		return r.repo.SetDaySleep(update.Message.From.ID, false, date)
	}
	return false, fmt.Errorf("it is impossible to recognize the answer")
}

//-----

func (r *ReportsService) SetBeginSleep(update *tgbotapi.Update) error {
	date, err := r.repo.GetDateLastDayReport(update.Message.From.ID)
	if err != nil {
		return err
	}
	timeBeginSleep, err := parsedTimeFromString(date, update.Message.Text)
	if err != nil {
		return err
	}

	if err := r.repo.SetBeginSleep(update.Message.From.ID, timeBeginSleep, date); err != nil {
		return err
	}
	return nil
}

func (r *ReportsService) SetDurationSleep(update *tgbotapi.Update) error {
	date, err := r.repo.GetDateLastDayReport(update.Message.From.ID)
	if err != nil {
		return err
	}

	minutes, err := strconv.Atoi(update.Message.Text)
	if err != nil {
		return fmt.Errorf("it is impossible to recognize the sleep score")
	}

	return r.repo.SetDurationSleep(update.Message.From.ID, minutes, date)
}

func (r *ReportsService) SetPhysicalActivity(update *tgbotapi.Update) error {
	date, err := r.repo.GetDateLastDayReport(update.Message.From.ID)
	if err != nil {
		return err
	}

	return r.repo.SetPhysicalActivity(update.Message.From.ID, update.Message.Text, date)
}

func (r *ReportsService) SetDrinkCaffein(update *tgbotapi.Update) (string, bool, error) {
	date, err := r.repo.GetDateLastDayReport(update.Message.From.ID)
	if err != nil {
		return "", false, err
	}

	switch update.Message.Text {
	case "Да", "да", "Yes", "yes":
		err := r.repo.SetDrinkCaffein(update.Message.From.ID, true, date)
		return date.Format("2006-01-02"), true, err
	case "Нет", "нет", "No", "no":
		err := r.repo.SetDrinkCaffein(update.Message.From.ID, false, date)
		if err != nil {
			return "", false, err
		}
		err = r.repo.CreateDayReport(update.Message.From.ID, date)
		return date.Format("2006-01-02"), false, err
	}
	return "", false, fmt.Errorf("it is impossible to recognize the answer")
}

func (r *ReportsService) SetQuantityCaffein(update *tgbotapi.Update) error {
	date, err := r.repo.GetDateLastDayReport(update.Message.From.ID)
	if err != nil {
		return err
	}

	count, err := strconv.Atoi(update.Message.Text)
	if err != nil {
		return fmt.Errorf("it is impossible to determine the amount of caffeine intake")
	}
	if count < 1 || count > 10 {
		return fmt.Errorf("incorrect number entered")
	}

	return r.repo.SetQuantityCaffein(update.Message.From.ID, count, date)
}

func (r *ReportsService) SetLastAppointment(update *tgbotapi.Update) (string, error) {
	date, err := r.repo.GetDateLastDayReport(update.Message.From.ID)
	if err != nil {
		return "", err
	}

	timeLastAppointment, err := parsedTimeFromString(date, update.Message.Text)
	if err != nil {
		return "", err
	}

	if err = r.repo.SetLastAppointment(update.Message.From.ID, timeLastAppointment, date); err != nil {
		return "", err
	}

	err = r.repo.CreateDayReport(update.Message.From.ID, date)

	return date.Format("2006-01-02"), err
}

func (r *ReportsService) GetAllNightReports(update *tgbotapi.Update) ([]models.NightReport, error) {
	return r.repo.GetAllNightReports(update.CallbackQuery.Message.Chat.ID)
}

func (r *ReportsService) GetAllDayReports(update *tgbotapi.Update) ([]models.DayReport, error) {
	return r.repo.GetAllDayReports(update.CallbackQuery.Message.Chat.ID)
}

func (r *ReportsService) GetAllMetrics(update *tgbotapi.Update) ([]models.Metrics, error) {
	nightReports, err := r.repo.GetAllNightReports(update.CallbackQuery.Message.Chat.ID)
	if err != nil {
		return []models.Metrics{}, err
	}

	var metrics []models.Metrics
	for _, val := range nightReports{
		metrics = append(metrics, calculatingMetrics(val))
	}
	return metrics, nil
}

//---------------------------------------------------------------

func calculatingMetrics(nightReport models.NightReport) models.Metrics {
	var metrics models.Metrics

	metrics.TIB = int((nightReport.Out_bed.Sub(nightReport.Into_bed)).Minutes())
	metrics.SOL = int(nightReport.Fall_asleep.Sub(nightReport.Into_bed).Minutes())
	metrics.NA = nightReport.Night_awakenings
	metrics.WASO = nightReport.Staying_awake
	metrics.TST = int(nightReport.Woke_up.Sub(nightReport.Fall_asleep).Minutes()) - metrics.WASO
	metrics.SE = (float64(metrics.TST) / float64(metrics.TIB)) * 100
	metrics.Date = nightReport.Date_report

	return metrics
}

func stringToTime(date string) (time.Time, error) {
	parsedTime, err := time.Parse("2006-01-02", date)
	if err != nil {
		return time.Time{}, err
	}
	return parsedTime, nil
}

func createBedTimeSimple(dayIntoBed time.Time, intoBed string) (time.Time, error) {
	bedTime, err := time.Parse("15:04", intoBed)
	if err != nil {
		return time.Time{}, fmt.Errorf("the time you specified could not be recognized")
	}

	targetDay := dayIntoBed
	if bedTime.Hour() >= 18 {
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

func parsedTimeFromString(day time.Time, timing string) (time.Time, error) {
	hourAndMinute, err := time.Parse("15:04", timing)
	if err != nil {
		return time.Time{}, fmt.Errorf("the time you specified could not be recognized")
	}

	return time.Date(
		day.Year(),
		day.Month(),
		day.Day(),
		hourAndMinute.Hour(),
		hourAndMinute.Minute(),
		0, 0,
		day.Location(),
	), nil
}
