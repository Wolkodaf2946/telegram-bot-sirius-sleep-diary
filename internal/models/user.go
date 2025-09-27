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

type NightReport struct {
	User_id          int64
	Into_bed         time.Time
	Fall_asleep      time.Time
	Night_awakenings int
	Staying_awake    int
	Woke_up          time.Time
	Out_bed          time.Time
	Sleep_quality    int
	Date_report      time.Time
}
