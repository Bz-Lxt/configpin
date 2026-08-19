package store

import (
	"context"
	"database/sql"

	"github.com/Bz-Lxt/configpin/types"
)

// RecordPut 幂等地写入一条版本并推进 key 的当前版本指针。
// 若该 (key, version) 已存在则仅更新当前指针，保证重放安全。
func (db *DB) RecordPut(ctx context.Context, key string, version int64, value, stamp string) error {
	if _, err := db.sql.ExecContext(ctx, `INSERT INTO versions(key,version,value,stamp,status)
		VALUES(?,?,?,?,?)
		ON CONFLICT(key, version) DO UPDATE SET value=excluded.value, stamp=excluded.stamp`,
		key, version, value, stamp, types.StatusActive); err != nil {
		return err
	}
	_, err := db.sql.ExecContext(ctx, `INSERT INTO keys(key,current_version,created,updated)
		VALUES(?,?,?,?)
		ON CONFLICT(key) DO UPDATE SET current_version=excluded.current_version, updated=excluded.updated`,
		key, version, stamp, stamp)
	return err
}

// RecordPin 幂等地把 key 钉住在指定版本。
func (db *DB) RecordPin(ctx context.Context, key string, version int64, stamp string) error {
	_, err := db.sql.ExecContext(ctx, `INSERT INTO keys(key,current_version,pinned_version,created,updated)
		VALUES(?,?,?,?,?)
		ON CONFLICT(key) DO UPDATE SET pinned_version=excluded.pinned_version, updated=excluded.updated`,
		key, version, version, stamp, stamp)
	return err
}

// RecordRollback 幂等地把 key 的当前版本指针指向指定版本并解除钉住。
func (db *DB) RecordRollback(ctx context.Context, key string, version int64, stamp string) error {
	_, err := db.sql.ExecContext(ctx, `INSERT INTO keys(key,current_version,pinned_version,created,updated)
		VALUES(?,?,?,?,?)
		ON CONFLICT(key) DO UPDATE SET current_version=excluded.current_version, pinned_version=0, updated=excluded.updated`,
		key, version, 0, stamp, stamp)
	return err
}

// GetVersion 读取指定 key 的某个版本。
func (db *DB) GetVersion(ctx context.Context, key string, version int64) (types.Version, error) {
	var v types.Version
	err := db.sql.QueryRowContext(ctx, `SELECT key,version,value,stamp,status
		FROM versions WHERE key=? AND version=?`, key, version).Scan(
		&v.Key, &v.Version, &v.Value, &v.Stamp, &v.Status)
	if err == sql.ErrNoRows {
		return v, types.ErrNotFound
	}
	return v, err
}

// ListVersions 按版本号升序列出 key 的全部版本。
func (db *DB) ListVersions(ctx context.Context, key string) ([]types.Version, error) {
	rows, err := db.sql.QueryContext(ctx, `SELECT key,version,value,stamp,status
		FROM versions WHERE key=? ORDER BY version`, key)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []types.Version
	for rows.Next() {
		var v types.Version
		if err := rows.Scan(&v.Key, &v.Version, &v.Value, &v.Stamp, &v.Status); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
