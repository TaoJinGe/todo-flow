package db

const schemaV3TaskSections = `
ALTER TABLE tasks ADD COLUMN section_id TEXT NOT NULL DEFAULT '';

CREATE TABLE task_sections (
	id         TEXT PRIMARY KEY,
	list_id    TEXT NOT NULL,
	name       TEXT NOT NULL,
	sort_order REAL NOT NULL DEFAULT 0,
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL,
	deleted_at TEXT NOT NULL DEFAULT '',
	version    INTEGER NOT NULL DEFAULT 1
);
CREATE INDEX idx_task_sections_list ON task_sections(list_id, sort_order);
CREATE INDEX idx_tasks_section ON tasks(section_id);
`
