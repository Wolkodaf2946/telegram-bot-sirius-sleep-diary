package repository

import (
	"fmt"
	"telegram-bot-sleep/internal/models"
	"time"

	"github.com/jmoiron/sqlx"
)

type ReportsPostgres struct {
	db *sqlx.DB
}

func NewReportsPostgres(db *sqlx.DB) *ReportsPostgres {
	return &ReportsPostgres{db: db}
}

// -------------------------------------

func (r *ReportsPostgres) GetUserState(userID int64) (string, error) {
	var state string
	query := fmt.Sprintf("SELECT user_state FROM %s WHERE user_id=$1", usersTable)
	if err := r.db.Get(&state, query, userID); err != nil {
		return "", err
	}
	return state, nil
}

func (r *ReportsPostgres) SetUserState(userID int64, state string) error {
	var num int
	query := fmt.Sprintf("UPDATE %s SET user_state=$1 WHERE user_id=$2 RETURNING 1", usersTable)
	if err := r.db.Get(&num, query, state, userID); err != nil {
		return err
	}
	return nil
}

func (r *ReportsPostgres) GetDateCreateDaysReports(userId int64) ([]time.Time, error) {
	var dates []time.Time
	query := fmt.Sprintf("SELECT date_report FROM %s WHERE user_id=$1", dayReportsTable)
	if err := r.db.Select(&dates, query, userId); err != nil {
		return []time.Time{}, err
	}
	return dates, nil
}

func (r *ReportsPostgres) GetDateCreateNightsReports(userId int64) ([]time.Time, error) {
	var dates []time.Time
	query := fmt.Sprintf("SELECT date_report FROM %s WHERE user_id=$1", nightReportsTable)
	if err := r.db.Select(&dates, query, userId); err != nil {
		return []time.Time{}, err
	}
	return dates, nil
}

func (r *ReportsPostgres) GetTimeIntoBed(userId int64, date time.Time) (time.Time, error) {
	var timing time.Time
	query := fmt.Sprintf("SELECT into_bed FROM %s WHERE user_id=$1 AND date_report=$2", nightReportsStatesTable)
	if err := r.db.Get(&timing, query, userId, date); err != nil {
		return time.Time{}, err
	}
	return timing, nil
}

func (r *ReportsPostgres) GetTimeFallAsleep(userId int64, date time.Time) (time.Time, error) {
	var timing time.Time
	query := fmt.Sprintf("SELECT fall_asleep FROM %s WHERE user_id=$1 AND date_report=$2", nightReportsStatesTable)
	if err := r.db.Get(&timing, query, userId, date); err != nil {
		return time.Time{}, err
	}
	return timing, nil
}

func (r *ReportsPostgres) GetTimeWokeUp(userId int64, date time.Time) (time.Time, error) {
	var timing time.Time
	query := fmt.Sprintf("SELECT woke_up FROM %s WHERE user_id=$1 AND date_report=$2", nightReportsStatesTable)
	if err := r.db.Get(&timing, query, userId, date); err != nil {
		return time.Time{}, err
	}
	return timing, nil
}

func (r *ReportsPostgres) DeleteLastReport(userId int64, format string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}

	var num int
	switch format {
	case "night":
		query := fmt.Sprintf("DELETE FROM %s WHERE created = (SELECT MAX(created) FROM %s) AND user_id=$1 RETURNING 1", nightReportsStatesTable, nightReportsStatesTable)
		row := tx.QueryRow(query, userId)
		if err := row.Scan(&num); err != nil {
			tx.Rollback()
			return err
		}
		return tx.Commit()
	case "day":
		query := fmt.Sprintf("DELETE FROM %s WHERE created = (SELECT MAX(created) FROM %s) AND user_id=$1 RETURNING 1", dayReportsStatesTable, dayReportsStatesTable)
		row := tx.QueryRow(query, userId)
		if err := row.Scan(&num); err != nil {
			tx.Rollback()
			return err
		}
		return tx.Commit()
	default:
		return fmt.Errorf("unknown format")
	}
}

//-------------------------------------

func (r *ReportsPostgres) SetDateNightReport(userId int64, date time.Time) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}

	var num int
	query := fmt.Sprintf("INSERT INTO %s (user_id, date_report) VALUES ($1, $2) RETURNING 1", nightReportsStatesTable)
	row := tx.QueryRow(query, userId, date)
	if err := row.Scan(&num); err != nil {
		tx.Rollback()
		return err
	}

	query = fmt.Sprintf("UPDATE %s SET user_state = $1 WHERE user_id=$2 RETURNING 1", usersTable)
	row = tx.QueryRow(query, models.ThirdNightStage, userId)
	if err := row.Scan(&num); err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}

func (r *ReportsPostgres) GetDateLastNightReport(userId int64) (time.Time, error) {
	var date time.Time
	query := fmt.Sprintf("SELECT date_report FROM %s WHERE created = (SELECT MAX(created) FROM %s) AND user_id=$1", nightReportsStatesTable, nightReportsStatesTable)
	if err := r.db.Get(&date, query, userId); err != nil {
		return time.Time{}, err
	}
	return date, nil
}

func (r *ReportsPostgres) SetIntoBedNightReport(userId int64, timeIntoBed time.Time, date time.Time) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}

	var num int
	query := fmt.Sprintf("UPDATE %s SET into_bed=$1 WHERE user_id=$2 AND date_report=$3 RETURNING 1", nightReportsStatesTable)
	row := tx.QueryRow(query, timeIntoBed, userId, date)
	if err := row.Scan(&num); err != nil {
		tx.Rollback()
		return err
	}
	query = fmt.Sprintf("UPDATE %s SET user_state = $1 WHERE user_id=$2 RETURNING 1", usersTable)
	row = tx.QueryRow(query, models.FourthNightStage, userId)
	if err := row.Scan(&num); err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}

func (r *ReportsPostgres) SetFallAsleep(userId int64, timeFallAsleep time.Time, date time.Time) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}

	var num int
	query := fmt.Sprintf("UPDATE %s SET fall_asleep=$1 WHERE user_id=$2 AND date_report=$3 RETURNING 1", nightReportsStatesTable)
	row := tx.QueryRow(query, timeFallAsleep, userId, date)
	if err := row.Scan(&num); err != nil {
		tx.Rollback()
		return err
	}

	query = fmt.Sprintf("UPDATE %s SET user_state = $1 WHERE user_id=$2 RETURNING 1", usersTable)
	row = tx.QueryRow(query, models.FifthNightStage, userId)
	if err := row.Scan(&num); err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}

func (r *ReportsPostgres) SetNightAwakenings(userId int64, quantity int, date time.Time) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}

	var num int
	query := fmt.Sprintf("UPDATE %s SET night_awakenings=$1 WHERE user_id=$2 AND date_report=$3 RETURNING 1", nightReportsStatesTable)
	row := tx.QueryRow(query, quantity, userId, date)
	if err := row.Scan(&num); err != nil {
		tx.Rollback()
		return err
	}
	if quantity == 0 {
		query = fmt.Sprintf("UPDATE %s SET user_state = $1 WHERE user_id=$2 RETURNING 1", usersTable)
		row = tx.QueryRow(query, models.SeventhNightStage, userId)
		if err := row.Scan(&num); err != nil {
			tx.Rollback()
			return err
		}
	} else {
		query = fmt.Sprintf("UPDATE %s SET user_state = $1 WHERE user_id=$2 RETURNING 1", usersTable)
		row = tx.QueryRow(query, models.SixthNightStage, userId)
		if err := row.Scan(&num); err != nil {
			tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

func (r *ReportsPostgres) SetStayingAwake(userId int64, quantity int, date time.Time) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}

	var num int
	query := fmt.Sprintf("UPDATE %s SET staying_awake=$1 WHERE user_id=$2 AND date_report=$3 RETURNING 1", nightReportsStatesTable)
	row := tx.QueryRow(query, quantity, userId, date)
	if err := row.Scan(&num); err != nil {
		tx.Rollback()
		return err
	}

	query = fmt.Sprintf("UPDATE %s SET user_state = $1 WHERE user_id=$2 RETURNING 1", usersTable)
	row = tx.QueryRow(query, models.SeventhNightStage, userId)
	if err := row.Scan(&num); err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}

func (r *ReportsPostgres) SetNightWokeUp(userId int64, timeWokeUp time.Time, date time.Time) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}

	var num int
	query := fmt.Sprintf("UPDATE %s SET woke_up=$1 WHERE user_id=$2 AND date_report=$3 RETURNING 1", nightReportsStatesTable)
	row := tx.QueryRow(query, timeWokeUp, userId, date)
	if err := row.Scan(&num); err != nil {
		tx.Rollback()
		return err
	}

	query = fmt.Sprintf("UPDATE %s SET user_state = $1 WHERE user_id=$2 RETURNING 1", usersTable)
	row = tx.QueryRow(query, models.EighthNightStage, userId)
	if err := row.Scan(&num); err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}

func (r *ReportsPostgres) SetNightOutBed(userId int64, timeOutBed time.Time, date time.Time) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}

	var num int
	query := fmt.Sprintf("UPDATE %s SET out_bed=$1 WHERE user_id=$2 AND date_report=$3 RETURNING 1", nightReportsStatesTable)
	row := tx.QueryRow(query, timeOutBed, userId, date)
	if err := row.Scan(&num); err != nil {
		tx.Rollback()
		return err
	}

	query = fmt.Sprintf("UPDATE %s SET user_state = $1 WHERE user_id=$2 RETURNING 1", usersTable)
	row = tx.QueryRow(query, models.NinthNightStage, userId)
	if err := row.Scan(&num); err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}

func (r *ReportsPostgres) SetNightPoints(userId int64, score int, date time.Time) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}

	var num int
	query := fmt.Sprintf("UPDATE %s SET sleep_quality=$1 WHERE user_id=$2 AND date_report=$3 RETURNING 1", nightReportsStatesTable)
	row := tx.QueryRow(query, score, userId, date)
	if err := row.Scan(&num); err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit()
}

func (r *ReportsPostgres) CreateNightReport(userId int64, date time.Time) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	var nightReport models.NightReport
	query := fmt.Sprintf("SELECT user_id, into_bed, fall_asleep, night_awakenings, staying_awake, woke_up, out_bed, sleep_quality, date_report FROM %s WHERE user_id=$1 AND date_report=$2", nightReportsStatesTable)
	row := tx.QueryRow(query, userId, date)
	if err := row.Scan(
		&nightReport.User_id,
		&nightReport.Into_bed,
		&nightReport.Fall_asleep,
		&nightReport.Night_awakenings,
		&nightReport.Staying_awake,
		&nightReport.Woke_up,
		&nightReport.Out_bed,
		&nightReport.Sleep_quality,
		&nightReport.Date_report,
	); err != nil {
		tx.Rollback()
		return err
	}

	var num int
	query = fmt.Sprintf("INSERT INTO %s (user_id, into_bed, fall_asleep, night_awakenings, staying_awake, woke_up, out_bed, sleep_quality, date_report) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING 1", nightReportsTable)
	row = tx.QueryRow(query, nightReport.User_id, nightReport.Into_bed, nightReport.Fall_asleep, nightReport.Night_awakenings, nightReport.Staying_awake, nightReport.Woke_up, nightReport.Out_bed, nightReport.Sleep_quality, nightReport.Date_report)
	if err := row.Scan(&num); err != nil {
		tx.Rollback()
		return err
	}
	query = fmt.Sprintf("UPDATE %s SET user_state = $1 WHERE user_id=$2 RETURNING 1", usersTable)
	row = tx.QueryRow(query, models.NilStage, userId)
	if err := row.Scan(&num); err != nil {
		tx.Rollback()
		return err
	}
	query = fmt.Sprintf("DELETE FROM %s WHERE user_id=$1 AND date_report=$2 RETURNING 1", nightReportsStatesTable)
	row = tx.QueryRow(query, userId, date)
	if err := row.Scan(&num); err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}

// -------------------------------------

func (r *ReportsPostgres) SetDateDayReport(userId int64, date time.Time) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}

	var num int
	query := fmt.Sprintf("INSERT INTO %s (user_id, date_report) VALUES ($1, $2) RETURNING 1", dayReportsStatesTable)
	row := tx.QueryRow(query, userId, date)
	if err := row.Scan(&num); err != nil {
		tx.Rollback()
		return err
	}

	query = fmt.Sprintf("UPDATE %s SET user_state = $1 WHERE user_id=$2 RETURNING 1", usersTable)
	row = tx.QueryRow(query, models.ThirdDayStage, userId)
	if err := row.Scan(&num); err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}

func (r *ReportsPostgres) GetDateLastDayReport(userId int64) (time.Time, error) {
	var date time.Time
	query := fmt.Sprintf("SELECT date_report FROM %s WHERE created = (SELECT MAX(created) FROM %s) AND user_id=$1", dayReportsStatesTable, dayReportsStatesTable)
	if err := r.db.Get(&date, query, userId); err != nil {
		return time.Time{}, err
	}
	return date, nil
}

func (r *ReportsPostgres) SetDaySleep(userId int64, flag bool, date time.Time) (bool, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return false, err
	}

	var num int
	query := fmt.Sprintf("UPDATE %s SET day_sleep=$1 WHERE user_id=$2 AND date_report=$3 RETURNING 1", dayReportsStatesTable)
	row := tx.QueryRow(query, flag, userId, date)
	if err := row.Scan(&num); err != nil {
		tx.Rollback()
		return false, err
	}
	if flag {
		query = fmt.Sprintf("UPDATE %s SET user_state = $1 WHERE user_id=$2 RETURNING 1", usersTable)
		row = tx.QueryRow(query, models.FourthDayStage, userId)
		if err := row.Scan(&num); err != nil {
			tx.Rollback()
			return false, err
		}
	} else {
		query = fmt.Sprintf("UPDATE %s SET user_state = $1 WHERE user_id=$2 RETURNING 1", usersTable)
		row = tx.QueryRow(query, models.SixthDayStage, userId)
		if err := row.Scan(&num); err != nil {
			tx.Rollback()
			return false, err
		}
	}

	return flag, tx.Commit()
}

func (r *ReportsPostgres) SetBeginSleep(userId int64, timeBeginSleep time.Time, date time.Time) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}

	var num int
	query := fmt.Sprintf("UPDATE %s SET begin_sleep=$1 WHERE user_id=$2 AND date_report=$3 RETURNING 1", dayReportsStatesTable)
	row := tx.QueryRow(query, timeBeginSleep, userId, date)
	if err := row.Scan(&num); err != nil {
		tx.Rollback()
		return err
	}

	query = fmt.Sprintf("UPDATE %s SET user_state = $1 WHERE user_id=$2 RETURNING 1", usersTable)
	row = tx.QueryRow(query, models.FifthDayStage, userId)
	if err := row.Scan(&num); err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit()
}

func (r *ReportsPostgres) SetDurationSleep(userId int64, minutes int, date time.Time) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}

	var num int
	query := fmt.Sprintf("UPDATE %s SET duration_sleep=$1 WHERE user_id=$2 AND date_report=$3 RETURNING 1", dayReportsStatesTable)
	row := tx.QueryRow(query, minutes, userId, date)
	if err := row.Scan(&num); err != nil {
		tx.Rollback()
		return err
	}

	query = fmt.Sprintf("UPDATE %s SET user_state = $1 WHERE user_id=$2 RETURNING 1", usersTable)
	row = tx.QueryRow(query, models.SixthDayStage, userId)
	if err := row.Scan(&num); err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit()
}

func (r *ReportsPostgres) SetPhysicalActivity(userId int64, activity string, date time.Time) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}

	var num int
	query := fmt.Sprintf("UPDATE %s SET physical_activity=$1 WHERE user_id=$2 AND date_report=$3 RETURNING 1", dayReportsStatesTable)
	row := tx.QueryRow(query, activity, userId, date)
	if err := row.Scan(&num); err != nil {
		tx.Rollback()
		return err
	}

	query = fmt.Sprintf("UPDATE %s SET user_state = $1 WHERE user_id=$2 RETURNING 1", usersTable)
	row = tx.QueryRow(query, models.SeventhDayStage, userId)
	if err := row.Scan(&num); err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit()
}

func (r *ReportsPostgres) SetDrinkCaffein(userId int64, flag bool, date time.Time) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}

	var num int
	query := fmt.Sprintf("UPDATE %s SET drink_caffeine=$1 WHERE user_id=$2 AND date_report=$3 RETURNING 1", dayReportsStatesTable)
	row := tx.QueryRow(query, flag, userId, date)
	if err := row.Scan(&num); err != nil {
		tx.Rollback()
		return err
	}
	if flag {
		query = fmt.Sprintf("UPDATE %s SET user_state = $1 WHERE user_id=$2 RETURNING 1", usersTable)
		row = tx.QueryRow(query, models.EighthDayStage, userId)
		if err := row.Scan(&num); err != nil {
			tx.Rollback()
			return err
		}
	} else {
		query = fmt.Sprintf("UPDATE %s SET user_state = $1 WHERE user_id=$2 RETURNING 1", usersTable)
		row = tx.QueryRow(query, models.NilStage, userId)
		if err := row.Scan(&num); err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit()
}

func (r *ReportsPostgres) SetQuantityCaffein(userId int64, count int, date time.Time) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}

	var num int
	query := fmt.Sprintf("UPDATE %s SET quantity_caffein=$1 WHERE user_id=$2 AND date_report=$3 RETURNING 1", dayReportsStatesTable)
	row := tx.QueryRow(query, count, userId, date)
	if err := row.Scan(&num); err != nil {
		tx.Rollback()
		return err
	}

	query = fmt.Sprintf("UPDATE %s SET user_state = $1 WHERE user_id=$2 RETURNING 1", usersTable)
	row = tx.QueryRow(query, models.NinthDayStage, userId)
	if err := row.Scan(&num); err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit()
}

func (r *ReportsPostgres) SetLastAppointment(userId int64, timeLastAppointment time.Time, date time.Time) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}

	var num int
	query := fmt.Sprintf("UPDATE %s SET last_appointment=$1 WHERE user_id=$2 AND date_report=$3 RETURNING 1", dayReportsStatesTable)
	row := tx.QueryRow(query, timeLastAppointment, userId, date)
	if err := row.Scan(&num); err != nil {
		tx.Rollback()
		return err
	}

	query = fmt.Sprintf("UPDATE %s SET user_state = $1 WHERE user_id=$2 RETURNING 1", usersTable)
	row = tx.QueryRow(query, models.NilStage, userId)
	if err := row.Scan(&num); err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit()
}

func (r *ReportsPostgres) CreateDayReport(userId int64, date time.Time) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	var dayReport models.DayReport
	query := fmt.Sprintf("SELECT user_id, day_sleep, begin_sleep, duration_sleep, physical_activity, drink_caffeine, quantity_caffein, last_appointment, date_report FROM %s WHERE user_id=$1 AND date_report=$2", dayReportsStatesTable)
	row := tx.QueryRow(query, userId, date)
	if err := row.Scan(
		&dayReport.User_id,
		&dayReport.Day_sleep,
		&dayReport.Begin_sleep,
		&dayReport.Duration_sleep,
		&dayReport.Physical_activity,
		&dayReport.Drink_caffeine,
		&dayReport.Quantity_caffein,
		&dayReport.Last_appointment,
		&dayReport.Date_report,
	); err != nil {
		tx.Rollback()
		return err
	}

	var num int
	query = fmt.Sprintf("INSERT INTO %s (user_id, day_sleep, begin_sleep, duration_sleep, physical_activity, drink_caffeine, quantity_caffein, last_appointment, date_report) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING 1", dayReportsTable)
	row = tx.QueryRow(query, dayReport.User_id, dayReport.Day_sleep, dayReport.Begin_sleep, dayReport.Duration_sleep, dayReport.Physical_activity, dayReport.Drink_caffeine, dayReport.Quantity_caffein, dayReport.Last_appointment, dayReport.Date_report)
	if err := row.Scan(&num); err != nil {
		tx.Rollback()
		return err
	}
	query = fmt.Sprintf("UPDATE %s SET user_state = $1 WHERE user_id=$2 RETURNING 1", usersTable)
	row = tx.QueryRow(query, models.NilStage, userId)
	if err := row.Scan(&num); err != nil {
		tx.Rollback()
		return err
	}
	query = fmt.Sprintf("DELETE FROM %s WHERE user_id=$1 AND date_report=$2 RETURNING 1", dayReportsStatesTable)
	row = tx.QueryRow(query, userId, date)
	if err := row.Scan(&num); err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}

func (r *ReportsPostgres) GetAllNightReports(userId int64) ([]models.NightReport, error) {
	var NightReports []models.NightReport
	query := fmt.Sprintf("SELECT user_id, into_bed, fall_asleep, night_awakenings, staying_awake, woke_up, out_bed, sleep_quality, date_report FROM %s WHERE user_id=$1", nightReportsTable)
	if err := r.db.Select(&NightReports, query, userId); err != nil {
		return []models.NightReport{}, err
	}
	return NightReports, nil
}

func (r *ReportsPostgres) GetAllDayReports(userId int64) ([]models.DayReport, error) {
	var DayReports []models.DayReport
	query := fmt.Sprintf("SELECT user_id, day_sleep, begin_sleep, duration_sleep, physical_activity, drink_caffeine, quantity_caffein, last_appointment, date_report FROM %s WHERE user_id=$1", dayReportsTable)
	if err := r.db.Select(&DayReports, query, userId); err != nil {
		return []models.DayReport{}, err
	}
	return DayReports, nil
}
