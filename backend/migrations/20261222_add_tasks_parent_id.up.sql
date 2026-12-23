-- Subtask support: tasks.parent_id (nullable, self-referencing).
-- A subtask points to its parent task; NULL means a top-level (principal)
-- task. The application applies this same change additively via GORM
-- AutoMigrate on boot (the project's migration mechanism); this file is
-- the versioned, reversible record of the change.
ALTER TABLE tasks ADD COLUMN IF NOT EXISTS parent_id UUID;
CREATE INDEX IF NOT EXISTS idx_tasks_parent_id ON tasks (parent_id);
