-- Reverts 20261222_add_tasks_parent_id.up.sql.
-- WARNING: dropping the column discards every subtask -> parent link.
DROP INDEX IF EXISTS idx_tasks_parent_id;
ALTER TABLE tasks DROP COLUMN IF EXISTS parent_id;
