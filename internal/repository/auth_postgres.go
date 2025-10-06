package repository

import (
	"fmt"
	"telegram-bot-sleep/internal/models"

	"github.com/jmoiron/sqlx"
)

type AuthPostgres struct {
	db *sqlx.DB
}

func NewAuthPostgres(db *sqlx.DB) *AuthPostgres {
	return &AuthPostgres{db: db}
}

func (a *AuthPostgres) GetUserIds() ([]int, error) {
	var ids []int
	query := fmt.Sprintf("SELECT user_id FROM %s", usersTable)
	if err := a.db.Select(&ids, query); err != nil {
		return []int{}, err
	}
	return ids, nil
}

func (a *AuthPostgres) GetTelegramById(telegramID int64) (models.User, error) {
	var user models.User
	query := fmt.Sprintf("SELECT * FROM %s WHERE user_id=$1", usersTable)
	if err := a.db.Get(&user, query, telegramID); err != nil {
		return models.User{}, err
	}
	return user, nil
}

func (a *AuthPostgres) GetTelegramByIdState(telegramID int64) error {
	var num int
	query := fmt.Sprintf("SELECT user_id FROM %s WHERE user_id=$1", userStatesTable)
	if err := a.db.Get(&num, query, telegramID); err != nil {
		return err
	}
	return nil
}

func (a *AuthPostgres) NewUser(userId int64, stepAskName string) error {
	var num int
	query := fmt.Sprintf("INSERT INTO %s (user_id, step) VALUES ($1, $2) RETURNING 1", userStatesTable)
	if err := a.db.Get(&num, query, userId, stepAskName); err != nil {
		return err
	}
	return nil
}

func (a *AuthPostgres) IsRegistering(userId int64) bool {
	var count int
	query := fmt.Sprintf("SELECT COUNT(1) FROM %s WHERE user_id = $1", userStatesTable)
	err := a.db.Get(&count, query, userId)
	if err != nil {
		return false
	}
	return count > 0
}

func (a *AuthPostgres) GetStepReg(userId int64) (string, error) {
	var step string
	query := fmt.Sprintf("SELECT step FROM %s WHERE user_id=$1", userStatesTable)
	err := a.db.Get(&step, query, userId)
	return step, err
}

//-----------------------------------------------

func (a *AuthPostgres) SetName(userId int64, step string, name string) error {
	tx, err := a.db.Begin()
	if err != nil {
		return err
	}

	var num int
	query := fmt.Sprintf("UPDATE %s SET step=$1, user_name=$2 WHERE user_id=$3 RETURNING 1", userStatesTable)
	row := tx.QueryRow(query, step, name, userId)
	if err := row.Scan(&num); err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}

func (a *AuthPostgres) SetGender(userId int64, step string, gender string) error {
	tx, err := a.db.Begin()
	if err != nil {
		return err
	}

	var num int
	query := fmt.Sprintf("UPDATE %s SET step=$1, gender=$2 WHERE user_id=$3 RETURNING 1", userStatesTable)
	row := tx.QueryRow(query, step, gender, userId)
	if err := row.Scan(&num); err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}

func (a *AuthPostgres) SetAge(userId int64, step string, age int) error {
	tx, err := a.db.Begin()
	if err != nil {
		return err
	}

	var num int
	query := fmt.Sprintf("UPDATE %s SET step=$1, age=$2 WHERE user_id=$3 RETURNING 1", userStatesTable)
	row := tx.QueryRow(query, step, age, userId)
	if err := row.Scan(&num); err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}

func (a *AuthPostgres) SetZone(userId int64, step string, timeZone int) error {
	tx, err := a.db.Begin()
	if err != nil {
		return err
	}

	var num int
	query := fmt.Sprintf("UPDATE %s SET step=$1, timezone=$2 WHERE user_id=$3 RETURNING 1", userStatesTable)
	row := tx.QueryRow(query, step, timeZone, userId)
	if err := row.Scan(&num); err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}

func (a *AuthPostgres) SetWakeUpAt(userId int64, step string, wakeUpAt string) error {
	tx, err := a.db.Begin()
	if err != nil {
		return err
	}

	var num int
	query := fmt.Sprintf("UPDATE %s SET step=$1, wakeup_at=$2 WHERE user_id=$3 RETURNING 1", userStatesTable)
	row := tx.QueryRow(query, step, wakeUpAt, userId)
	if err := row.Scan(&num); err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}

func (a *AuthPostgres) SetNewUser(userId int64) error {
	var user models.User

	query := fmt.Sprintf("SELECT user_id, user_name, gender, age, timezone, wakeup_at FROM %s WHERE user_id=$1", userStatesTable)
	if err := a.db.Get(&user, query, userId); err != nil {
		return err
	}

	tx, err := a.db.Begin()
	if err != nil {
		return err
	}
	var num int

	query = fmt.Sprintf("DELETE FROM %s WHERE user_id=$1 RETURNING 1", userStatesTable)
	row := tx.QueryRow(query, userId)
	if err := row.Scan(&num); err != nil {
		tx.Rollback()
		return err
	}

	query = fmt.Sprintf("INSERT INTO %s (user_id, user_name, gender, age, timezone, wakeup_at) VALUES ($1, $2, $3, $4, $5, $6) RETURNING 1", usersTable)
	row = tx.QueryRow(query, user.User_id, user.Name, user.Gender, user.Age, user.Timezone, user.WakeupAt)
	if err := row.Scan(&num); err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit()
}

//-----------------------

func (a *AuthPostgres) DeleteUser(userId int64) error {
	tx, err := a.db.Begin()
	if err != nil {
		return err
	}
	var num int

	query := fmt.Sprintf("DELETE FROM %s WHERE user_id=$1", usersTable)
	row := tx.QueryRow(query, userId)
	if err := row.Scan(&num); err != nil && err.Error() != "sql: no rows in result set"{
		tx.Rollback()
		return err
	}

	query = fmt.Sprintf("DELETE FROM %s WHERE user_id=$1", userStatesTable)
	row = tx.QueryRow(query, userId)
	if err := row.Scan(&num); err != nil && err.Error() != "sql: no rows in result set" {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}

func (a *AuthPostgres) GetUserName(userId int64) (string, error) {
	var name string
	query := fmt.Sprintf("SELECT user_name FROM %s WHERE user_id=$1", usersTable)
	if err := a.db.Get(&name, query, userId); err != nil {
		return "", err
	}
	return name, nil
}

func (a *AuthPostgres) GetUserTiming(userId int64) (int, string, error) {
	var timeZone int
	var timing string
	
	query := fmt.Sprintf("SELECT timezone, wakeup_at FROM %s WHERE user_id=$1", usersTable)
	row := a.db.QueryRow(query, userId)
	if err := row.Scan(&timeZone, &timing); err != nil {
		return 0,"", err
	}
	return timeZone, timing, nil
}