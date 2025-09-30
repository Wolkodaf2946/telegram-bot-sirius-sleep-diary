-- +goose Up
-- +goose StatementBegin
CREATE TABLE users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INT NOT NULL UNIQUE,
    user_name TEXT,
    gender TEXT CHECK(gender IN ('W', 'M')),
    age INT CHECK(age BETWEEN 12 AND 90),
    timezone INT CHECK(timezone BETWEEN -2 AND 12),
    wakeup_at TEXT,
    created TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE user_states(
    user_id   INT REFERENCES users(id) ON DELETE CASCADE,
    step      TEXT,
    user_name TEXT,
    gender    TEXT CHECK(gender IN ('W', 'M')),
    age       INT CHECK(age BETWEEN 12 AND 90),
    timezone  INT CHECK(timezone BETWEEN -2 AND 12),
    wakeup_at TEXT,
    updated   TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE users;
DROP TABLE user_states;
-- +goose StatementEnd