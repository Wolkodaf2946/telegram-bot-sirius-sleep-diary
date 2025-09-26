-- +goose Up
-- +goose StatementBegin

ALTER TABLE users
ADD COLUMN user_state TEXT DEFAULT 'nil';

CREATE TABLE day_reports (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INT REFERENCES users(id) ON DELETE CASCADE,

    day_sleep BOOLEAN DEFAULT 0,
    quantity_sleep INT CHECK(day_sleep = 1),
    slep_duration INT CHECK(day_sleep = 1),

    physical_activity BOOLEAN DEFAULT 0,
    timeing TIMESTAMP CHECK(physical_activity = 1),
    quantity_time INT CHECK(physical_activity = 1),
    intensity TEXT CHECK(physical_activity = 1),

    drink_caffeine BOOLEAN DEFAULT 0,
    quantity_caffein INT CHECK(drink_caffeine = 1),
    last_appointment TIMESTAMP,

    date_report TIMESTAMP,
    created TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE day_states (
    user_id INT REFERENCES users(id) ON DELETE CASCADE,

    day_sleep BOOLEAN DEFAULT 0,
    quantity_sleep INT CHECK(day_sleep = 1),
    slep_duration INT CHECK(day_sleep = 1),

    physical_activity BOOLEAN DEFAULT 0,
    timeing TIMESTAMP CHECK(physical_activity = 1),
    quantity_time INT CHECK(physical_activity = 1),
    intensity TEXT CHECK(physical_activity = 1),

    drink_caffeine BOOLEAN DEFAULT 0,
    quantity_caffein INT CHECK(drink_caffeine = 1),
    last_appointment TIMESTAMP,

    date_report TIMESTAMP,
    created TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE night_reports (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INT REFERENCES users(id) ON DELETE CASCADE,

    into_bed TIMESTAMP,
    fall_asleep TIMESTAMP,

    night_awakenings INT,
    staying_awake INT CHECK(
        (night_awakenings > 0 AND staying_awake IS NOT NULL) OR 
        (night_awakenings = 0 AND staying_awake IS NULL) OR
        (night_awakenings IS NULL AND staying_awake IS NULL)
        ),

    woke_up TIMESTAMP,
    out_bed TIMESTAMP,

    sleep_quality INT CHECK(sleep_quality BETWEEN 1 AND 10),

    date_report TIMESTAMP,
    created TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
 
CREATE TABLE night_states (
    user_id INT REFERENCES users(id) ON DELETE CASCADE,

    into_bed TIMESTAMP,
    fall_asleep TIMESTAMP,

    night_awakenings INT,
    staying_awake INT CHECK(
        (night_awakenings > 0 AND staying_awake IS NOT NULL) OR 
        (night_awakenings = 0 AND staying_awake IS NULL) OR
        (night_awakenings IS NULL AND staying_awake IS NULL)
        ),

    woke_up TIMESTAMP,
    out_bed TIMESTAMP,

    sleep_quality INT CHECK(sleep_quality BETWEEN 1 AND 10),

    date_report TIMESTAMP,
    created TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE users
DROP COLUMN user_state;

DROP TABLE day_reports;
DROP TABLE day_states;
DROP TABLE night_reports;
DROP TABLE night_states;
-- +goose StatementEnd