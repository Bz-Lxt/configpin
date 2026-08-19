package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/Bz-Lxt/configpin/catalog"
	"github.com/Bz-Lxt/configpin/clock"
	"github.com/Bz-Lxt/configpin/config"
	"github.com/Bz-Lxt/configpin/event"
	"github.com/Bz-Lxt/configpin/idgen"
	"github.com/Bz-Lxt/configpin/ledger"
	"github.com/Bz-Lxt/configpin/metric"
	"github.com/Bz-Lxt/configpin/policy"
	"github.com/Bz-Lxt/configpin/store"
	"github.com/Bz-Lxt/configpin/textutil"
	"github.com/Bz-Lxt/configpin/types"
	"github.com/Bz-Lxt/configpin/wal"
)

// Vault 是配置钉住库的领域引擎，组合 SQLite 持久化与 WAL 预写日志。
type Vault struct {
	mu     sync.RWMutex
	cfg    config.Config
	db     *store.DB
	wal    *wal.Journal
	clock  clock.Clock
	metric *metric.Counters
	events *event.Bus
	audit  *ledger.Book
}

// Open 创建或打开数据目录下的库与 WAL，并重放日志使最后一次成功提交可见。
func Open(cfg config.Config) (*Vault, error) {
	cfg, err := config.Normalize(cfg)
	if err != nil {
		return nil, err
	}
	clk := clock.Beijing{}
	db, err := store.Open(config.SQLitePath(cfg.Dir), clk)
	if err != nil {
		return nil, err
	}
	j, err := wal.Open(config.WALPath(cfg.Dir))
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	v := &Vault{
		cfg: cfg, db: db, wal: j, clock: clk,
		metric: metric.New(), events: event.New(128), audit: ledger.New(),
	}
	if err := v.replay(); err != nil {
		_ = v.Close()
		return nil, err
	}
	return v, nil
}

// OpenWithClock 用注入时钟打开库，便于测试。
func OpenWithClock(cfg config.Config, clk clock.Clock) (*Vault, error) {
	cfg, err := config.Normalize(cfg)
	if err != nil {
		return nil, err
	}
	clk = clock.Of(clk)
	db, err := store.Open(config.SQLitePath(cfg.Dir), clk)
	if err != nil {
		return nil, err
	}
	j, err := wal.Open(config.WALPath(cfg.Dir))
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	v := &Vault{
		cfg: cfg, db: db, wal: j, clock: clk,
		metric: metric.New(), events: event.New(128), audit: ledger.New(),
	}
	if err := v.replay(); err != nil {
		_ = v.Close()
		return nil, err
	}
	return v, nil
}

// Close 关闭库与日志，重复调用安全。
func (v *Vault) Close() error {
	v.mu.Lock()
	defer v.mu.Unlock()
	_ = v.wal.Close()
	return v.db.Close()
}

// Clock 返回引擎使用的时钟。
func (v *Vault) Clock() clock.Clock { return v.clock }

// Config 返回归一化后的配置。
func (v *Vault) Config() config.Config { return v.cfg }

// replay 重放 WAL 中全部记录，按顺序幂等地把每个写动作落到 SQLite。
// 已提交到 SQLite 的记录会被 ON CONFLICT 跳过插入，但 SET 语句按顺序生效，
// 最终状态等于最后一条记录的效果——进程被杀死后重启即可恢复最后一次成功提交。
func (v *Vault) replay() error {
	recs, err := wal.ReplayFile(v.wal.Path())
	if err != nil {
		return err
	}
	ctx := context.Background()
	for _, rec := range recs {
		var p wal.Payload
		if err := json.Unmarshal(rec.Body, &p); err != nil {
			return fmt.Errorf("replay seq %d: %w", rec.Seq, err)
		}
		switch rec.Op {
		case catalog.Ops[0]: // put
			if err := v.db.RecordPut(ctx, p.Key, p.Version, p.Value, p.Stamp); err != nil {
				return err
			}
		case catalog.Ops[1]: // pin
			if err := v.db.RecordPin(ctx, p.Key, p.Version, p.Stamp); err != nil {
				return err
			}
		case catalog.Ops[2]: // rollback
			if err := v.db.RecordRollback(ctx, p.Key, p.Version, p.Stamp); err != nil {
				return err
			}
		}
		v.events.Publish(event.Event{Kind: event.KindReplay, ID: p.Key, Note: rec.Op})
	}
	return nil
}

// Checkpoint 记录当前北京时间作为检查点写入 meta。
func (v *Vault) Checkpoint(ctx context.Context) error {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.db.SetMeta(ctx, "checkpoint", clock.Format(v.clock.Now()))
}

// Audit 返回审计簿的副本。
func (v *Vault) Audit() []ledger.Entry {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.audit.All()
}

// Ledger 在内部审计簿追加一条记录。
func (v *Vault) record(op, key, note string) {
	v.audit.Add(ledger.Entry{ID: idgen.Next(op, v.clock), Kind: op, Note: note})
}

func (v *Vault) validateKey(key string) (string, error) {
	key = textutil.NormalizeKey(key)
	if !textutil.NonEmpty(key) {
		return "", types.ErrInvalid
	}
	if len(key) > policy.MaxKeyLen(0) {
		return "", types.ErrInvalid
	}
	return key, nil
}

func (v *Vault) clipValue(value string) string {
	return textutil.Clip(value, policy.MaxValueLen(0))
}
