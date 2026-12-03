-- +goose Up
-- REFACTORING §7.3: инварианты, которые раньше держались только в коде.
-- Отрицательный интервал не имеет смысла; 0 — одноразовая задача.
ALTER TABLE tasks
    ADD CONSTRAINT chk_tasks_interval_sec_nonneg CHECK (interval_sec >= 0);

-- Блокировка целостна, только когда locked_by и locked_at заданы (или сняты) вместе.
ALTER TABLE tasks
    ADD CONSTRAINT chk_tasks_lock_pair CHECK ((locked_by IS NULL) = (locked_at IS NULL));

-- +goose Down
ALTER TABLE tasks DROP CONSTRAINT IF EXISTS chk_tasks_lock_pair;
ALTER TABLE tasks DROP CONSTRAINT IF EXISTS chk_tasks_interval_sec_nonneg;
