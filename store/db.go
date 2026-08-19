package store

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"

	"github.com/Bz-Lxt/configpin/clock"

	_ "modernc.org/sqlite"
)

// DB 封装 SQLite 连接与时钟。
type DB struct {
	sql   *sql.DB
	clock clock.Clock
	path  string
}

// Open 创建或打开指定路径的 SQLite 数据库，建表并设置单连接串行化。
func Open(path string, clk clock.Clock) (*DB, error) {
	clk = clock.Of(clk)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	sqlDB, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(1)
	if _, err := sqlDB.Exec(schemaSQL); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	return &DB{sql: sqlDB, clock: clk, path: path}, nil
}

// Close 关闭数据库连接。
func (db *DB) Close() error {
	if db == nil || db.sql == nil {
		return nil
	}
	return db.sql.Close()
}

// SQL 返回底层 *sql.DB，供高级用法使用。
func (db *DB) SQL() *sql.DB { return db.sql }

// Clock 返回数据库使用的时钟。
func (db *DB) Clock() clock.Clock { return db.clock }

// Path 返回数据库文件路径。
func (db *DB) Path() string { return db.path }

// SetMeta 写入键值形式的元数据。
func (db *DB) SetMeta(ctx context.Context, key, value string) error {
	_, err := db.sql.ExecContext(ctx, `INSERT INTO meta(key,value) VALUES(?,?)
		ON CONFLICT(key) DO UPDATE SET value=excluded.value`, key, value)
	return err
}

// Meta 读取元数据，键不存在返回空串。
func (db *DB) Meta(ctx context.Context, key string) (string, error) {
	var v string
	err := db.sql.QueryRowContext(ctx, `SELECT value FROM meta WHERE key=?`, key).Scan(&v)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return v, err
}
