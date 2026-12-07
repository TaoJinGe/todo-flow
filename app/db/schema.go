package db

// schemaV1 是初始 schema。所有时间戳为 UTC RFC3339 字符串，日期为本地日历日期 YYYY-MM-DD。
const schemaV1 = `
CREATE TABLE lists (
	id          TEXT PRIMARY KEY,
	name        TEXT NOT NULL,
	color       TEXT NOT NULL DEFAULT '#3b82f6',
	icon        TEXT NOT NULL DEFAULT 'list',
	kind        TEXT NOT NULL DEFAULT 'list',
	folder_id   TEXT NOT NULL DEFAULT '',
	sort_order  REAL NOT NULL DEFAULT 0,
	view_mode   TEXT NOT NULL DEFAULT 'board',
	sort_by     TEXT NOT NULL DEFAULT 'manual',
	group_by    TEXT NOT NULL DEFAULT 'section',
	archived    INTEGER NOT NULL DEFAULT 0,
	rule_json   TEXT NOT NULL DEFAULT '',
	created_at  TEXT NOT NULL,
	updated_at  TEXT NOT NULL,
	deleted_at  TEXT NOT NULL DEFAULT '',
	version     INTEGER NOT NULL DEFAULT 1
);
CREATE INDEX idx_lists_kind ON lists(kind, deleted_at);
CREATE INDEX idx_lists_folder ON lists(folder_id);

CREATE TABLE tasks (
	id                TEXT PRIMARY KEY,
	list_id           TEXT NOT NULL DEFAULT 'inbox',
	parent_id         TEXT NOT NULL DEFAULT '',
	title             TEXT NOT NULL,
	notes             TEXT NOT NULL DEFAULT '',
	status            TEXT NOT NULL DEFAULT 'todo',
	priority          INTEGER NOT NULL DEFAULT 0,
	due_date          TEXT NOT NULL DEFAULT '',
	due_time          TEXT NOT NULL DEFAULT '',
	all_day           INTEGER NOT NULL DEFAULT 0,
	start_date        TEXT NOT NULL DEFAULT '',
	start_time        TEXT NOT NULL DEFAULT '',
	repeat_rule       TEXT NOT NULL DEFAULT '',
	repeat_until      TEXT NOT NULL DEFAULT '',
	completed_at      TEXT NOT NULL DEFAULT '',
	sort_order        REAL NOT NULL DEFAULT 0,
	pinned            INTEGER NOT NULL DEFAULT 0,
	quadrant_override INTEGER NOT NULL DEFAULT 0,
	created_at        TEXT NOT NULL,
	updated_at        TEXT NOT NULL,
	deleted_at        TEXT NOT NULL DEFAULT '',
	version           INTEGER NOT NULL DEFAULT 1
);
CREATE INDEX idx_tasks_list ON tasks(list_id, deleted_at, status);
CREATE INDEX idx_tasks_parent ON tasks(parent_id);
CREATE INDEX idx_tasks_due ON tasks(due_date, status, deleted_at);
CREATE INDEX idx_tasks_completed ON tasks(completed_at);
CREATE INDEX idx_tasks_updated ON tasks(updated_at);
CREATE INDEX idx_tasks_deleted ON tasks(deleted_at);

CREATE TABLE tags (
	id          TEXT PRIMARY KEY,
	name        TEXT NOT NULL,
	color       TEXT NOT NULL DEFAULT '#64748b',
	created_at  TEXT NOT NULL,
	updated_at  TEXT NOT NULL,
	deleted_at  TEXT NOT NULL DEFAULT '',
	version     INTEGER NOT NULL DEFAULT 1
);
CREATE INDEX idx_tags_name ON tags(name);

CREATE TABLE task_tags (
	task_id TEXT NOT NULL,
	tag_id  TEXT NOT NULL,
	PRIMARY KEY (task_id, tag_id)
);
CREATE INDEX idx_task_tags_tag ON task_tags(tag_id);

CREATE TABLE reminders (
	id             TEXT PRIMARY KEY,
	task_id        TEXT NOT NULL,
	remind_at      TEXT NOT NULL,
	offset_minutes INTEGER NOT NULL DEFAULT 0,
	sent           INTEGER NOT NULL DEFAULT 0,
	created_at     TEXT NOT NULL,
	updated_at     TEXT NOT NULL,
	deleted_at     TEXT NOT NULL DEFAULT '',
	version        INTEGER NOT NULL DEFAULT 1
);
CREATE INDEX idx_reminders_task ON reminders(task_id);
CREATE INDEX idx_reminders_time ON reminders(remind_at, sent);

CREATE TABLE attachments (
	id          TEXT PRIMARY KEY,
	task_id     TEXT NOT NULL,
	name        TEXT NOT NULL,
	path        TEXT NOT NULL,
	size        INTEGER NOT NULL DEFAULT 0,
	mime        TEXT NOT NULL DEFAULT '',
	created_at  TEXT NOT NULL,
	updated_at  TEXT NOT NULL,
	deleted_at  TEXT NOT NULL DEFAULT '',
	version     INTEGER NOT NULL DEFAULT 1
);
CREATE INDEX idx_attachments_task ON attachments(task_id);

CREATE TABLE habits (
	id            TEXT PRIMARY KEY,
	name          TEXT NOT NULL,
	icon          TEXT NOT NULL DEFAULT 'check',
	color         TEXT NOT NULL DEFAULT '#22c55e',
	frequency     TEXT NOT NULL DEFAULT '{"type":"daily"}',
	goal          INTEGER NOT NULL DEFAULT 1,
	reminder_time TEXT NOT NULL DEFAULT '',
	archived      INTEGER NOT NULL DEFAULT 0,
	sort_order    REAL NOT NULL DEFAULT 0,
	created_at    TEXT NOT NULL,
	updated_at    TEXT NOT NULL,
	deleted_at    TEXT NOT NULL DEFAULT '',
	version       INTEGER NOT NULL DEFAULT 1
);

CREATE TABLE habit_logs (
	id          TEXT PRIMARY KEY,
	habit_id    TEXT NOT NULL,
	date        TEXT NOT NULL,
	count       INTEGER NOT NULL DEFAULT 1,
	note        TEXT NOT NULL DEFAULT '',
	created_at  TEXT NOT NULL,
	updated_at  TEXT NOT NULL,
	deleted_at  TEXT NOT NULL DEFAULT '',
	version     INTEGER NOT NULL DEFAULT 1
);
CREATE INDEX idx_habit_logs_habit ON habit_logs(habit_id, date);
CREATE UNIQUE INDEX idx_habit_logs_unique ON habit_logs(habit_id, date) WHERE deleted_at = '';

CREATE TABLE focus_sessions (
	id              TEXT PRIMARY KEY,
	task_id         TEXT NOT NULL DEFAULT '',
	mode            TEXT NOT NULL DEFAULT 'pomodoro',
	planned_seconds INTEGER NOT NULL DEFAULT 0,
	actual_seconds  INTEGER NOT NULL DEFAULT 0,
	started_at      TEXT NOT NULL,
	ended_at        TEXT NOT NULL DEFAULT '',
	completed       INTEGER NOT NULL DEFAULT 0,
	note            TEXT NOT NULL DEFAULT '',
	created_at      TEXT NOT NULL,
	updated_at      TEXT NOT NULL,
	deleted_at      TEXT NOT NULL DEFAULT '',
	version         INTEGER NOT NULL DEFAULT 1
);
CREATE INDEX idx_focus_started ON focus_sessions(started_at);

CREATE TABLE settings (
	key        TEXT PRIMARY KEY,
	value      TEXT NOT NULL,
	updated_at TEXT NOT NULL
);

CREATE TABLE sync_state (
	key   TEXT PRIMARY KEY,
	value TEXT NOT NULL
);

CREATE TABLE changes (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	entity     TEXT NOT NULL,
	entity_id  TEXT NOT NULL,
	op         TEXT NOT NULL,
	payload    TEXT NOT NULL,
	created_at TEXT NOT NULL,
	synced     INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX idx_changes_synced ON changes(synced, id);
`
