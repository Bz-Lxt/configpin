package store

import "context"

// MetaKey 是预定义的元数据键。
const (
	MetaCheckpoint = "checkpoint"
	MetaOpened     = "opened"
	MetaCompacted  = "compacted"
)

// MetaKeys 列出全部元数据键。
func (db *DB) MetaKeys(ctx context.Context) ([]string, error) {
	rows, err := db.sql.QueryContext(ctx, `SELECT key FROM meta ORDER BY key`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	return out, rows.Err()
}

// MetaDelete 删除一条元数据。
func (db *DB) MetaDelete(ctx context.Context, key string) error {
	_, err := db.sql.ExecContext(ctx, `DELETE FROM meta WHERE key=?`, key)
	return err
}

// MetaSetIfAbsent 仅在键不存在时写入元数据，返回是否实际写入。
func (db *DB) MetaSetIfAbsent(ctx context.Context, key, value string) (bool, error) {
	res, err := db.sql.ExecContext(ctx, `INSERT INTO meta(key,value) VALUES(?,?)
		ON CONFLICT(key) DO NOTHING`, key, value)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

// TouchOpened 记录本次打开时间戳。
func (db *DB) TouchOpened(ctx context.Context, stamp string) error {
	return db.SetMeta(ctx, MetaOpened, stamp)
}
