package store

import (
	"context"
	"database/sql"

	"github.com/Bz-Lxt/configpin/types"
)

// GetKey 读取 key 的当前状态（当前版本指针与钉住版本指针）。
func (db *DB) GetKey(ctx context.Context, key string) (types.KeyInfo, error) {
	var k types.KeyInfo
	err := db.sql.QueryRowContext(ctx, `SELECT key,current_version,pinned_version,created,updated
		FROM keys WHERE key=?`, key).Scan(
		&k.Key, &k.Current, &k.Pinned, &k.Created, &k.Updated)
	if err == sql.ErrNoRows {
		return k, types.ErrNotFound
	}
	if err != nil {
		return k, err
	}
	k.Versions, err = db.CountVersions(ctx, key)
	return k, err
}

// ListKeys 列出全部 key 的状态，按更新时间倒序。
func (db *DB) ListKeys(ctx context.Context) ([]types.KeyInfo, error) {
	rows, err := db.sql.QueryContext(ctx, `SELECT key,current_version,pinned_version,created,updated
		FROM keys ORDER BY updated DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []types.KeyInfo
	for rows.Next() {
		var k types.KeyInfo
		if err := rows.Scan(&k.Key, &k.Current, &k.Pinned, &k.Created, &k.Updated); err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range out {
		out[i].Versions, _ = db.CountVersions(ctx, out[i].Key)
	}
	return out, nil
}

// NextVersion 返回 key 的下一个版本号（现有最大值 +1），无记录时返回 1。
func (db *DB) NextVersion(ctx context.Context, key string) (int64, error) {
	var maxv sql.NullInt64
	err := db.sql.QueryRowContext(ctx, `SELECT MAX(version) FROM versions WHERE key=?`, key).Scan(&maxv)
	if err != nil {
		return 0, err
	}
	if !maxv.Valid {
		return 1, nil
	}
	return maxv.Int64 + 1, nil
}

// CountVersions 统计 key 的版本数。
func (db *DB) CountVersions(ctx context.Context, key string) (int, error) {
	var n int
	err := db.sql.QueryRowContext(ctx, `SELECT COUNT(1) FROM versions WHERE key=?`, key).Scan(&n)
	return n, err
}

// CountKeys 统计 key 总数。
func (db *DB) CountKeys(ctx context.Context) (int, error) {
	var n int
	err := db.sql.QueryRowContext(ctx, `SELECT COUNT(1) FROM keys`).Scan(&n)
	return n, err
}

// CountPinned 统计处于钉住状态的 key 数。
func (db *DB) CountPinned(ctx context.Context) (int, error) {
	var n int
	err := db.sql.QueryRowContext(ctx, `SELECT COUNT(1) FROM keys WHERE pinned_version > 0`).Scan(&n)
	return n, err
}

// CountAllVersions 统计全库版本总数。
func (db *DB) CountAllVersions(ctx context.Context) (int, error) {
	var n int
	err := db.sql.QueryRowContext(ctx, `SELECT COUNT(1) FROM versions`).Scan(&n)
	return n, err
}

// MaxVersion 返回 key 的最大版本号，无记录返回 0。
func (db *DB) MaxVersion(ctx context.Context, key string) (int64, error) {
	var maxv sql.NullInt64
	err := db.sql.QueryRowContext(ctx, `SELECT MAX(version) FROM versions WHERE key=?`, key).Scan(&maxv)
	if err != nil {
		return 0, err
	}
	if !maxv.Valid {
		return 0, nil
	}
	return maxv.Int64, nil
}

// DeleteKey 删除 key 及其全部版本，供运维清理使用。
func (db *DB) DeleteKey(ctx context.Context, key string) error {
	if _, err := db.sql.ExecContext(ctx, `DELETE FROM versions WHERE key=?`, key); err != nil {
		return err
	}
	_, err := db.sql.ExecContext(ctx, `DELETE FROM keys WHERE key=?`, key)
	return err
}

// Compact 执行 VACUUM 回收空间。
func (db *DB) Compact(ctx context.Context) error {
	_, err := db.sql.ExecContext(ctx, `VACUUM`)
	return err
}
