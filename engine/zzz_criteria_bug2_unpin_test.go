package engine_test

import (
	"context"
	"testing"

	"github.com/Bz-Lxt/configpin/config"
	"github.com/Bz-Lxt/configpin/engine"
	"github.com/Bz-Lxt/configpin/types"
)

// openFix opens a vault over a fresh temp directory and closes it on cleanup.
func openFix(t *testing.T) *engine.Vault {
	t.Helper()
	v, err := engine.Open(config.Config{Dir: t.TempDir(), Addr: ":0"})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = v.Close() })
	return v
}

// assertNoPanic runs fn and fails the test cleanly if it panics, so the
// failure is reproducible per iteration under -count=N rather than aborting
// the whole test binary on the first panic.
func assertNoPanic(t *testing.T, fn func()) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("unexpected panic: %v", r)
		}
	}()
	fn()
}

// Unpin of a key that exists but is not pinned must be a safe no-op:
// it returns no error and leaves the current version visible through Get.
// 回退正解里对未钉住 key 的早退分支后，本用例必须重新变红（空指针解引用）。
func TestUnpinUnpinnedKeyIsNoOp(t *testing.T) {
	v := openFix(t)
	ctx := context.Background()

	if _, err := v.Put(ctx, "probe", "v1"); err != nil {
		t.Fatalf("put: %v", err)
	}

	// key exists and is not pinned -> Unpin must not fail or panic.
	assertNoPanic(t, func() {
		if err := v.Unpin(ctx, "probe"); err != nil {
			t.Fatalf("unpin unpinned key should be a no-op, got %v", err)
		}
	})

	// state unchanged: the current version is still visible.
	got, err := v.Get(ctx, "probe")
	if err != nil {
		t.Fatalf("get after noop unpin: %v", err)
	}
	if got.Value != "v1" || got.Version != 1 {
		t.Fatalf("state changed after noop unpin: %+v", got)
	}
}

// Unpin of a pinned key still resolves and clears the pin so Get follows the
// current version again. Locks the regression to the no-op path only.
func TestUnpinPinnedKeyClearsPin(t *testing.T) {
	v := openFix(t)
	ctx := context.Background()

	v1, _ := v.Put(ctx, "k", "1")
	if _, err := v.Put(ctx, "k", "2"); err != nil {
		t.Fatalf("put2: %v", err)
	}
	if err := v.Pin(ctx, "k", v1.Version); err != nil {
		t.Fatalf("pin: %v", err)
	}
	if got, _ := v.Get(ctx, "k"); got.Value != "1" {
		t.Fatalf("pinned want 1 got %s", got.Value)
	}

	if err := v.Unpin(ctx, "k"); err != nil {
		t.Fatalf("unpin pinned key: %v", err)
	}
	if got, _ := v.Get(ctx, "k"); got.Value != "2" {
		t.Fatalf("after unpin want current 2 got %s", got.Value)
	}
}

// Sanity: unpinning a missing key surfaces not-found rather than panicking.
func TestUnpinMissingKeyNotFound(t *testing.T) {
	v := openFix(t)
	if err := v.Unpin(context.Background(), "ghost"); err != types.ErrNotFound {
		t.Fatalf("unpin missing want not found got %v", err)
	}
}

