package config

import "path/filepath"

// SQLitePath 返回数据目录下的 SQLite 数据库路径。
func SQLitePath(dir string) string { return filepath.Join(dir, "pin.sqlite") }

// WALPath 返回数据目录下的预写日志路径。
func WALPath(dir string) string { return filepath.Join(dir, "journal.wal") }
