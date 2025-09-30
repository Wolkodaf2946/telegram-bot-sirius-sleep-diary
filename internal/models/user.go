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

type DayReport struct {
	User_id           int64
	Day_sleep         bool
	Begin_sleep       time.Time
	Duration_sleep    int
	Physical_activity string
	Drink_caffeine    bool
	Quantity_caffein  int
	Last_appointment  time.Time
	Date_report       time.Time
}

type Metrics struct {
	TIB  int     // time in bed
	SOL  int     // sleep onset latency
	NA   int     // number of awakenings
	WASO int     // wake after sleep onset
	TST  int     // total sleep time
	SE   float64 // sleep efficiency
	Date time.Time
}
