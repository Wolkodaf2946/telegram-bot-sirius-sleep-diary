-- +goose Up
-- +goose StatementBegin
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL UNIQUE,
    user_name TEXT,
    gender TEXT CHECK(gender IN ('W', 'M')),
    age INT CHECK(age BETWEEN 12 AND 90),
    timezone INT CHECK(timezone BETWEEN -2 AND 12),
    wakeup_at TEXT,
    created TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE TABLE user_states(
    user_id BIGINT REFERENCES users(user_id) ON DELETE CASCADE,
    step TEXT,
    user_name TEXT,
    gender TEXT CHECK(gender IN ('W', 'M')),
    age INT CHECK(age BETWEEN 12 AND 90),
    timezone INT CHECK(timezone BETWEEN -2 AND 12),
    wakeup_at TEXT,
    updated TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE user_states;
DROP TABLE users;
-- +goose StatementEnd