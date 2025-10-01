-- +goose Up
-- +goose StatementBegin
BEGIN;

ALTER TABLE user_states 
DROP CONSTRAINT user_states_user_id_fkey;

ALTER TABLE user_states 
ALTER COLUMN user_id TYPE INT;

ALTER TABLE user_states 
ADD CONSTRAINT user_states_user_id_fkey 
FOREIGN KEY (user_id) REFERENCES users(user_id) ON DELETE CASCADE;

COMMIT;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Откат: INT → BIGINT
BEGIN;

ALTER TABLE user_states 
DROP CONSTRAINT user_states_user_id_fkey;

ALTER TABLE user_states 
ALTER COLUMN user_id TYPE BIGINT;

ALTER TABLE user_states 
ADD CONSTRAINT user_states_user_id_fkey 
FOREIGN KEY (user_id) REFERENCES users(user_id) ON DELETE CASCADE;

COMMIT;
-- +goose StatementEnd
