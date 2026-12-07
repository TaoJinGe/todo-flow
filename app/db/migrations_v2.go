package db

const schemaV2ICSImports = `
CREATE TABLE ics_imports (
	uid         TEXT PRIMARY KEY,
	task_id     TEXT NOT NULL,
	imported_at TEXT NOT NULL
);
`
