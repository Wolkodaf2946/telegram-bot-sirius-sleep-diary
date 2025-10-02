-- +goose Up
-- +goose StatementBegin

ALTER TABLE users
ADD COLUMN user_state TEXT DEFAULT 'nil';

CREATE TABLE day_reports (
    id SERIAL PRIMARY KEY,
    user_id INT REFERENCES users(user_id) ON DELETE CASCADE,

    day_sleep BOOLEAN,
    begin_sleep TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    duration_sleep INT DEFAULT 0,

    physical_activity TEXT,

    drink_caffeine BOOLEAN,
    quantity_caffein INT DEFAULT 0,
    last_appointment TIMESTAMP WITH TIME ZONE DEFAULT NOW(),

    date_report TIMESTAMP WITH TIME ZONE,
    created TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE TABLE day_states (
    user_id INT REFERENCES users(user_id) ON DELETE CASCADE,

    day_sleep BOOLEAN,
    begin_sleep TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    duration_sleep INT DEFAULT 0,

    physical_activity TEXT,

    drink_caffeine BOOLEAN,
    quantity_caffein INT DEFAULT 0,
    last_appointment TIMESTAMP WITH TIME ZONE DEFAULT NOW(),

    date_report TIMESTAMP WITH TIME ZONE,
    created TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE TABLE night_reports (
    id SERIAL PRIMARY KEY,
    user_id INT REFERENCES users(user_id) ON DELETE CASCADE,

    into_bed TIMESTAMP WITH TIME ZONE,
    fall_asleep TIMESTAMP WITH TIME ZONE,

    night_awakenings INT,
    staying_awake INT DEFAULT 0,

    woke_up TIMESTAMP WITH TIME ZONE,
    out_bed TIMESTAMP WITH TIME ZONE,

    sleep_quality INT CHECK(sleep_quality BETWEEN 1 AND 10),

    date_report TIMESTAMP WITH TIME ZONE,
    created TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
 
CREATE TABLE night_states (
    user_id INT REFERENCES users(user_id) ON DELETE CASCADE,

    into_bed TIMESTAMP WITH TIME ZONE,
    fall_asleep TIMESTAMP WITH TIME ZONE,

    night_awakenings INT,
    staying_awake INT DEFAULT 0,

    woke_up TIMESTAMP WITH TIME ZONE,
    out_bed TIMESTAMP WITH TIME ZONE,

    sleep_quality INT CHECK(sleep_quality BETWEEN 1 AND 10),

    date_report TIMESTAMP WITH TIME ZONE,
    created TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE night_states;
DROP TABLE night_reports;
DROP TABLE day_states;
DROP TABLE day_reports;

ALTER TABLE users
DROP COLUMN user_state;
-- +goose StatementEnd