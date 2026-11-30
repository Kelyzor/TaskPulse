DROP INDEX IF EXISTS idx_tasks_client_id;
ALTER TABLE tasks DROP CONSTRAINT IF EXISTS fk_tasks_client;
ALTER TABLE tasks DROP COLUMN IF EXISTS client_id;

DROP INDEX IF EXISTS idx_clients_user_id;
DROP TABLE IF EXISTS clients;
