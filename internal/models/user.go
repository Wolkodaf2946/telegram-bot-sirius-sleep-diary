package models

import "time"

type User struct {
	ID                 int64     `db:"id"`
	User_id            int64     `db:"user_id"`
	Name               string    `db:"user_name"`
	Gender             string    `db:"gender"`
	Age                int       `db:"age"`
	Timezone           string    `db:"timezone"`
	WakeupAt           string    `db:"wakeup_at"`
	Creation_timestamp time.Time `db:"created"`
	User_State         string    `db:"user_state"`
}
