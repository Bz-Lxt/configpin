package engine

import (
	"context"

	"github.com/Bz-Lxt/configpin/clock"
	"github.com/Bz-Lxt/configpin/types"
)

// Snapshot 返回 key 当前生效版本的只读视图，供运维页与探针使用。
func (v *Vault) Snapshot(ctx context.Context, key string) (types.Version, error) {
	return v.Get(ctx, key)
}

// MetaStamp 读取检查点时间戳。
func (v *Vault) MetaStamp(ctx context.Context, key string) (string, error) {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.db.Meta(ctx, key)
}

// MetaSet 写入一条元数据。
func (v *Vault) MetaSet(ctx context.Context, key, value string) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.db.SetMeta(ctx, key, value)
}

// PutStamped 用显式时间戳写入版本，便于在重放或回填场景下复现状态。
func (v *Vault) PutStamped(ctx context.Context, key, value, stamp string) (types.Version, error) {
	if err := ctx.Err(); err != nil {
		return types.Version{}, types.ErrCanceled
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return types.Version{}, types.ErrCanceled
	}
	key, err := v.validateKey(key)
	if err != nil {
		return types.Version{}, err
	}
	if stamp == "" {
		stamp = clock.Format(v.clock.Now())
	}
	value = v.clipValue(value)
	version, err := v.db.NextVersion(ctx, key)
	if err != nil {
		return types.Version{}, err
	}
	rec := types.Version{Key: key, Version: version, Value: value, Stamp: stamp, Status: types.StatusActive}
	if err := v.db.RecordPut(ctx, key, version, value, stamp); err != nil {
		return rec, err
	}
	v.metric.Add("put", 1)
	return rec, nil
}
