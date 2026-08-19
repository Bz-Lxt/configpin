package engine

import (
	"context"
	"strconv"

	"github.com/Bz-Lxt/configpin/clock"
	"github.com/Bz-Lxt/configpin/event"
	"github.com/Bz-Lxt/configpin/types"
)

// Get 返回 key 当前生效的版本：钉住则取钉住版本，否则取当前版本。
func (v *Vault) Get(ctx context.Context, key string) (types.Version, error) {
	key, err := v.validateKey(key)
	if err != nil {
		return types.Version{}, err
	}
	v.mu.RLock()
	defer v.mu.RUnlock()
	info, err := v.db.GetKey(ctx, key)
	if err != nil {
		return types.Version{}, err
	}
	ver := info.Effective()
	if ver <= 0 {
		return types.Version{}, types.ErrNotFound
	}
	got, err := v.db.GetVersion(ctx, key, ver)
	if err != nil {
		return types.Version{}, err
	}
	if info.IsPinned() {
		got.Status = types.StatusPinned
	} else {
		got.Status = types.StatusCurrent
	}
	return got, nil
}

// History 按 version 升序列出 key 的全部版本。
func (v *Vault) History(ctx context.Context, key string) ([]types.Version, error) {
	key, err := v.validateKey(key)
	if err != nil {
		return nil, err
	}
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.db.ListVersions(ctx, key)
}

// Keys 列出全部 key 的状态。
func (v *Vault) Keys(ctx context.Context) ([]types.KeyInfo, error) {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.db.ListKeys(ctx)
}

// KeyInfo 读取单个 key 的状态。
func (v *Vault) KeyInfo(ctx context.Context, key string) (types.KeyInfo, error) {
	key, err := v.validateKey(key)
	if err != nil {
		return types.KeyInfo{}, err
	}
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.db.GetKey(ctx, key)
}

// Latest 返回 key 版本号最大的版本（与当前生效版本可能不同）。
func (v *Vault) Latest(ctx context.Context, key string) (types.Version, error) {
	key, err := v.validateKey(key)
	if err != nil {
		return types.Version{}, err
	}
	v.mu.RLock()
	defer v.mu.RUnlock()
	maxv, err := v.db.MaxVersion(ctx, key)
	if err != nil {
		return types.Version{}, err
	}
	if maxv <= 0 {
		return types.Version{}, types.ErrNotFound
	}
	return v.db.GetVersion(ctx, key, maxv)
}

// Unpin 解除 key 的钉住状态，使 Get 回到当前版本指针。
func (v *Vault) Unpin(ctx context.Context, key string) error {
	if err := ctx.Err(); err != nil {
		return types.ErrCanceled
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return types.ErrCanceled
	}
	key, err := v.validateKey(key)
	if err != nil {
		return err
	}
	info, err := v.db.GetKey(ctx, key)
	if err != nil {
		return err
	}
	if !info.IsPinned() {
		return nil
	}
	now := clock.Format(v.clock.Now())
	if err := v.db.RecordRollback(ctx, key, info.Current, now); err != nil {
		return err
	}
	snap := v.versionSnapshot(ctx, key, info.Pinned)
	v.metric.Add("unpin", 1)
	v.events.Publish(event.Event{Kind: "unpin", ID: key, Note: strconv.FormatInt(snap.Version, 10)})
	return nil
}

// versionSnapshot 取 key 指定版本的只读快照，供审计事件携带版本号。
func (v *Vault) versionSnapshot(ctx context.Context, key string, version int64) *types.Version {
	ver, err := v.db.GetVersion(ctx, key, version)
	if err != nil {
		return nil
	}
	return &ver
}

// KeysCount 返回 key 总数。
func (v *Vault) KeysCount(ctx context.Context) (int, error) {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.db.CountKeys(ctx)
}

// VersionsCount 返回 key 的版本数。
func (v *Vault) VersionsCount(ctx context.Context, key string) (int, error) {
	key, err := v.validateKey(key)
	if err != nil {
		return 0, err
	}
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.db.CountVersions(ctx, key)
}

// RecentVersions 跨全部 key 返回最近的版本列表。
func (v *Vault) RecentVersions(ctx context.Context, limit int) ([]types.Version, error) {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.db.ListAllVersions(ctx, limit)
}
