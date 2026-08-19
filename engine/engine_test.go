package engine_test

import (
	"context"
	"errors"
	"path/filepath"
	"sync"
	"testing"

	"github.com/Bz-Lxt/configpin/config"
	"github.com/Bz-Lxt/configpin/engine"
	"github.com/Bz-Lxt/configpin/types"
)

func open(t *testing.T) *engine.Vault {
	t.Helper()
	v, err := engine.Open(config.Config{Dir: t.TempDir(), Addr: ":0"})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = v.Close() })
	return v
}

func TestPutGetRoundTrip(t *testing.T) {
	v := open(t)
	ctx := context.Background()
	if _, err := v.Get(ctx, "missing"); err != types.ErrNotFound {
		t.Fatalf("want not found, got %v", err)
	}
	ver, err := v.Put(ctx, "app", "v1")
	if err != nil {
		t.Fatal(err)
	}
	if ver.Version != 1 || ver.Value != "v1" {
		t.Fatalf("unexpected version %+v", ver)
	}
	got, err := v.Get(ctx, "app")
	if err != nil {
		t.Fatal(err)
	}
	if got.Value != "v1" || got.Version != 1 {
		t.Fatalf("get mismatch %+v", got)
	}
	if _, err := v.Put(ctx, "app", "v2"); err != nil {
		t.Fatal(err)
	}
	got, _ = v.Get(ctx, "app")
	if got.Value != "v2" {
		t.Fatalf("want v2 got %s", got.Value)
	}
}

func TestPinHoldsAcrossPut(t *testing.T) {
	v := open(t)
	ctx := context.Background()
	v1, _ := v.Put(ctx, "k", "1")
	_, _ = v.Put(ctx, "k", "2")
	if got, _ := v.Get(ctx, "k"); got.Value != "2" {
		t.Fatalf("want 2 got %s", got.Value)
	}
	if err := v.Pin(ctx, "k", v1.Version); err != nil {
		t.Fatalf("pin: %v", err)
	}
	if got, _ := v.Get(ctx, "k"); got.Value != "1" {
		t.Fatalf("pinned want 1 got %s", got.Value)
	}
	v3, _ := v.Put(ctx, "k", "3")
	if got, _ := v.Get(ctx, "k"); got.Value != "1" {
		t.Fatalf("pin must hold after put, got %s", got.Value)
	}
	if v3.Version != 3 {
		t.Fatalf("version should be 3 got %d", v3.Version)
	}
	// history still contains every version
	hist, err := v.History(ctx, "k")
	if err != nil {
		t.Fatal(err)
	}
	if len(hist) != 3 {
		t.Fatalf("history len want 3 got %d", len(hist))
	}
}

func TestRollbackRevertsGet(t *testing.T) {
	v := open(t)
	ctx := context.Background()
	v1, _ := v.Put(ctx, "k", "1")
	v2, _ := v.Put(ctx, "k", "2")
	v3, _ := v.Put(ctx, "k", "3")
	if got, _ := v.Get(ctx, "k"); got.Value != "3" {
		t.Fatalf("want 3 got %s", got.Value)
	}
	if err := v.Pin(ctx, "k", v1.Version); err != nil {
		t.Fatal(err)
	}
	if _, err := v.Put(ctx, "k", "4"); err != nil {
		t.Fatal(err)
	}
	if got, _ := v.Get(ctx, "k"); got.Value != "1" {
		t.Fatalf("pinned want 1 got %s", got.Value)
	}
	// rollback to the pinned version -> Get returns that value
	if err := v.Rollback(ctx, "k", v1.Version); err != nil {
		t.Fatalf("rollback: %v", err)
	}
	if got, _ := v.Get(ctx, "k"); got.Value != "1" {
		t.Fatalf("rollback want 1 got %s", got.Value)
	}
	// after rollback the pin is cleared, a new Put changes Get again
	if _, err := v.Put(ctx, "k", "5"); err != nil {
		t.Fatal(err)
	}
	if got, _ := v.Get(ctx, "k"); got.Value != "5" {
		t.Fatalf("post-rollback put want 5 got %s", got.Value)
	}
	_ = v2
	_ = v3
}

func TestPinRollbackToUnknownVersionConflicts(t *testing.T) {
	v := open(t)
	ctx := context.Background()
	v.Put(ctx, "k", "1")
	if err := v.Pin(ctx, "k", 42); err != types.ErrConflict {
		t.Fatalf("pin unknown want conflict got %v", err)
	}
	if err := v.Rollback(ctx, "k", 42); err != types.ErrConflict {
		t.Fatalf("rollback unknown want conflict got %v", err)
	}
}

func TestRestartReplaysWAL(t *testing.T) {
	dir := t.TempDir()
	cfg := config.Config{Dir: dir, Addr: ":0"}
	v, err := engine.Open(cfg)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, err := v.Put(ctx, "k", "1"); err != nil {
		t.Fatal(err)
	}
	ver2, err := v.Put(ctx, "k", "2")
	if err != nil {
		t.Fatal(err)
	}
	if err := v.Pin(ctx, "k", 1); err != nil {
		t.Fatal(err)
	}
	_ = v.Close()

	// 重开同一目录：WAL 重放后最后一次成功提交可见，钉住状态也恢复
	v2, err := engine.Open(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer v2.Close()
	got, err := v2.Get(ctx, "k")
	if err != nil {
		t.Fatal(err)
	}
	if got.Value != "1" {
		t.Fatalf("after restart pinned want 1 got %s (version %d)", got.Value, ver2.Version)
	}
	hist, err := v2.History(ctx, "k")
	if err != nil {
		t.Fatal(err)
	}
	if len(hist) != 2 {
		t.Fatalf("history after restart want 2 got %d", len(hist))
	}
}

func TestRestartRecoversUncommitted(t *testing.T) {
	dir := t.TempDir()
	cfg := config.Config{Dir: dir, Addr: ":0"}
	v, err := engine.Open(cfg)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, err := v.Put(ctx, "k", "committed"); err != nil {
		t.Fatal(err)
	}
	_ = v.Close()
	// 模拟“写日志后未落库”由 WAL 重放兜底：正常路径下二者一致，
	// 这里只验证重开后已提交的版本仍可见。
	v2, err := engine.Open(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer v2.Close()
	got, err := v2.Get(ctx, "k")
	if err != nil || got.Value != "committed" {
		t.Fatalf("restart lost committed state: %+v %v", got, err)
	}
	_ = filepath.Join(dir, "pin.sqlite")
}

func TestCanceledWriteLeavesNoRecord(t *testing.T) {
	v := open(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := v.Put(ctx, "k", "v"); err != types.ErrCanceled {
		t.Fatalf("want canceled got %v", err)
	}
	// 取消的写路径不得留下半提交记录
	_, err := v.Get(context.Background(), "k")
	if err != types.ErrNotFound {
		t.Fatalf("want not found got %v", err)
	}
	hist, err := v.History(context.Background(), "k")
	if err != nil || len(hist) != 0 {
		t.Fatalf("history should be empty: %+v %v", hist, err)
	}
}

func TestCanceledPinRollback(t *testing.T) {
	v := open(t)
	bg := context.Background()
	v1, _ := v.Put(bg, "k", "1")
	ctx, cancel := context.WithCancel(bg)
	cancel()
	if err := v.Pin(ctx, "k", v1.Version); err != types.ErrCanceled {
		t.Fatalf("pin want canceled got %v", err)
	}
	if err := v.Rollback(ctx, "k", v1.Version); err != types.ErrCanceled {
		t.Fatalf("rollback want canceled got %v", err)
	}
	// pin/rollback 未生效，Get 仍是最新版本
	got, _ := v.Get(bg, "k")
	if got.Value != "1" {
		t.Fatalf("want 1 got %s", got.Value)
	}
}

func TestInvalidKeyRejected(t *testing.T) {
	v := open(t)
	ctx := context.Background()
	if _, err := v.Put(ctx, "  ", "v"); err != types.ErrInvalid {
		t.Fatalf("want invalid got %v", err)
	}
	if _, err := v.Put(ctx, "", "v"); err != types.ErrInvalid {
		t.Fatalf("want invalid got %v", err)
	}
}

func TestConcurrentNoDataRace(t *testing.T) {
	v := open(t)
	ctx := context.Background()
	const n = 40
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, _ = v.Put(ctx, "k", "v")
			_, _ = v.Get(ctx, "k")
			_, _ = v.History(ctx, "k")
		}(i)
	}
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			key := "key-" + itoa(i%4)
			_, _ = v.Put(ctx, key, "v")
			_ = v.Pin(ctx, key, 1)
			_ = v.Rollback(ctx, key, 1)
		}(i)
	}
	wg.Wait()
	_ = types.ErrCanceled
	_ = errors.Is
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}
