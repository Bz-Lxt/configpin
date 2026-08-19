package store

// schemaSQL 是建库脚本，幂等执行。
const schemaSQL = `
CREATE TABLE IF NOT EXISTS meta(
	key TEXT PRIMARY KEY,
	value TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS keys(
	key TEXT PRIMARY KEY,
	current_version INTEGER NOT NULL DEFAULT 0,
	pinned_version INTEGER NOT NULL DEFAULT 0,
	created TEXT NOT NULL,
	updated TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS versions(
	key TEXT NOT NULL,
	version INTEGER NOT NULL,
	value TEXT NOT NULL,
	stamp TEXT NOT NULL,
	status TEXT NOT NULL,
	PRIMARY KEY(key, version)
);
CREATE INDEX IF NOT EXISTS idx_versions_key ON versions(key);
CREATE INDEX IF NOT EXISTS idx_keys_updated ON keys(updated);
`
