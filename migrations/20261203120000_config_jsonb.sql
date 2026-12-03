-- +goose Up
-- REFACTORING §7.2: config VARCHAR -> JSONB. Валидность JSON теперь гарантирует БД.
-- USING упадёт, если в существующих строках лежит невалидный JSON, — это и есть точка контроля.
ALTER TABLE tasks
    ALTER COLUMN config TYPE JSONB USING config::jsonb;

-- config nullable. jsonb_typeof(NULL) IS NULL, а CHECK запрещает только FALSE,
-- так что NULL проходит; условие записано явно для читаемости.
ALTER TABLE tasks
    ADD CONSTRAINT chk_tasks_config_object CHECK (config IS NULL OR jsonb_typeof(config) = 'object');

-- +goose Down
ALTER TABLE tasks DROP CONSTRAINT IF EXISTS chk_tasks_config_object;

ALTER TABLE tasks
    ALTER COLUMN config TYPE VARCHAR USING config::text;
