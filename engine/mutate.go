package engine

import (
	"context"
	"encoding/json"
	"strconv"

	"github.com/Bz-Lxt/configpin/catalog"
	"github.com/Bz-Lxt/configpin/clock"
	"github.com/Bz-Lxt/configpin/event"
	"github.com/Bz-Lxt/configpin/types"
	"github.com/Bz-Lxt/configpin/wal"
)

// Put 写入 key 的一条新版本并推进当前指针。
// 已取消的上下文立即返回可识别为取消的错误，且不留任何半提交记录。
func (v *Vault) Put(ctx context.Context, key, value string) (types.Version, error) {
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
	value = v.clipValue(value)
	// 版本号的分配与落库必须在同一临界区内完成：NextVersion 读取的是
	// 已落库的最大版本号，若在分配与落库之间释放锁，并发的 Put 会在
	// 前一条落库前读到相同的最大值，分到同一版本号，最终被 ON CONFLICT
	// 覆盖而丢失历史行。WAL 追加也纳入临界区，保持日志与落库顺序一致。
	version, err := v.db.NextVersion(ctx, key)
	if err != nil {
		return types.Version{}, err
	}
	now := clock.Format(v.clock.Now())
	p := wal.Payload{Key: key, Version: version, Value: value, Stamp: now}
	body, _ := json.Marshal(p)
	if err := v.wal.Append(wal.Record{Op: catalog.Ops[0], Body: body, Stamp: now}); err != nil {
		return types.Version{}, err
	}
	rec := types.Version{Key: key, Version: version, Value: value, Stamp: now, Status: types.StatusActive}
	if err := v.db.RecordPut(ctx, key, version, value, now); err != nil {
		return rec, err
	}
	v.metric.Add("put", 1)
	v.events.Publish(event.Event{Kind: event.KindPut, ID: key, Note: strconv.FormatInt(version, 10)})
	v.record(catalog.Ops[0], key, strconv.FormatInt(version, 10))
	return rec, nil
}

// Pin 把 key 钉住在指定版本。钉住后新的 Put 不会改变 Get 的返回值。
func (v *Vault) Pin(ctx context.Context, key string, version int64) error {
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
	if version <= 0 {
		return types.ErrInvalid
	}
	if _, err := v.db.GetVersion(ctx, key, version); err != nil {
		if err == types.ErrNotFound {
			return types.ErrConflict
		}
		return err
	}
	now := clock.Format(v.clock.Now())
	p := wal.Payload{Key: key, Version: version, Stamp: now}
	body, _ := json.Marshal(p)
	if err := v.wal.Append(wal.Record{Op: catalog.Ops[1], Body: body, Stamp: now}); err != nil {
		return err
	}
	if err := v.db.RecordPin(ctx, key, version, now); err != nil {
		return err
	}
	v.metric.Add("pin", 1)
	v.events.Publish(event.Event{Kind: event.KindPin, ID: key, Note: strconv.FormatInt(version, 10)})
	v.record(catalog.Ops[1], key, strconv.FormatInt(version, 10))
	return nil
}

// Rollback 把 key 的当前指针指向指定版本并解除钉住，使后续 Put 重新改变 Get。
func (v *Vault) Rollback(ctx context.Context, key string, version int64) error {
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
	if version <= 0 {
		return types.ErrInvalid
	}
	if _, err := v.db.GetVersion(ctx, key, version); err != nil {
		if err == types.ErrNotFound {
			return types.ErrConflict
		}
		return err
	}
	now := clock.Format(v.clock.Now())
	p := wal.Payload{Key: key, Version: version, Stamp: now}
	body, _ := json.Marshal(p)
	if err := v.wal.Append(wal.Record{Op: catalog.Ops[2], Body: body, Stamp: now}); err != nil {
		return err
	}
	if err := v.db.RecordRollback(ctx, key, version, now); err != nil {
		return err
	}
	v.metric.Add("rollback", 1)
	v.events.Publish(event.Event{Kind: event.KindRollback, ID: key, Note: strconv.FormatInt(version, 10)})
	v.record(catalog.Ops[2], key, strconv.FormatInt(version, 10))
	return nil
}
