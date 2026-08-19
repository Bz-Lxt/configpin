package store

import (
	"context"
	"database/sql"

	"github.com/Bz-Lxt/configpin/types"
)

// ListAllVersions 跨全部 key 按时间戳倒序列出版本，limit 非正数时取 50。
func (db *DB) ListAllVersions(ctx context.Context, limit int) ([]types.Version, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := db.sql.QueryContext(ctx, `SELECT key,version,value,stamp,status
		FROM versions ORDER BY stamp DESC LIMIT ?`, limit)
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

// VersionsRange 按 version 升序返回 key 在 [from,to] 区间的版本。
func (db *DB) VersionsRange(ctx context.Context, key string, from, to int64) ([]types.Version, error) {
	if to < from {
		from, to = to, from
	}
	rows, err := db.sql.QueryContext(ctx, `SELECT key,version,value,stamp,status
		FROM versions WHERE key=? AND version>=? AND version<=? ORDER BY version`, key, from, to)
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

// MinVersion 返回 key 的最小版本号，无记录返回 0。
func (db *DB) MinVersion(ctx context.Context, key string) (int64, error) {
	var minv sql.NullInt64
	err := db.sql.QueryRowContext(ctx, `SELECT MIN(version) FROM versions WHERE key=?`, key).Scan(&minv)
	if err != nil {
		return 0, err
	}
	if !minv.Valid {
		return 0, nil
	}
	return minv.Int64, nil
}
