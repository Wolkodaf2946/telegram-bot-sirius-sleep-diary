-- +goose Up
-- +goose StatementBegin

ALTER TABLE users
ADD COLUMN user_state TEXT DEFAULT 'nil';

CREATE TABLE day_reports (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INT REFERENCES users(id) ON DELETE CASCADE,

    day_sleep BOOLEAN,
    begin_sleep TIMESTAMP DEFAULT 0,
    duration_sleep INT DEFAULT 0,

    physical_activity TEXT,

    drink_caffeine BOOLEAN,
    quantity_caffein INT DEFAULT 0,
    last_appointment TIMESTAMP DEFAULT 0,

    date_report TIMESTAMP,
    created TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE day_states (
    user_id INT REFERENCES users(id) ON DELETE CASCADE,

    day_sleep BOOLEAN,
    begin_sleep TIMESTAMP DEFAULT 0,
    duration_sleep INT DEFAULT 0,

    physical_activity TEXT,

    drink_caffeine BOOLEAN,
    quantity_caffein INT DEFAULT 0,
    last_appointment TIMESTAMP DEFAULT 0,

    date_report TIMESTAMP,
    created TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE night_reports (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INT REFERENCES users(id) ON DELETE CASCADE,

    into_bed TIMESTAMP,
    fall_asleep TIMESTAMP,

    night_awakenings INT,
    staying_awake INT DEFAULT 0,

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
    staying_awake INT DEFAULT 0,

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