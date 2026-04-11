DROP TRIGGER IF EXISTS trigger_set_updated_at ON tasks;
DROP FUNCTION IF EXISTS set_updated_at;

DROP INDEX IF EXISTS idx_tasks_status;
DROP INDEX IF EXISTS idx_tasks_assignee_id;
DROP INDEX IF EXISTS idx_tasks_project_id;
DROP INDEX IF EXISTS idx_projects_owner_id;

DROP TABLE IF EXISTS tasks;
DROP TABLE IF EXISTS projects;
DROP TABLE IF EXISTS users;

DROP TYPE IF EXISTS task_status;
DROP TYPE IF EXISTS task_priority;

-- we usually avoid dropping uuid in big projects cuz other tables might be using it
DROP EXTENSION IF EXISTS "uuid-ossp";