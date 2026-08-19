package engine_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/Bz-Lxt/configpin/clock"
	"github.com/Bz-Lxt/configpin/config"
	"github.com/Bz-Lxt/configpin/engine"
)

// slowClock 在每次 Now() 时短暂停顿，把并发写之间“分配版本号—落库版本号”
// 的窗口撑开到可观察的尺度，使版本号分配与落库的非原子性稳定暴露。
type slowClock struct {
	delay time.Duration
}

func (c slowClock) Now() time.Time {
	time.Sleep(c.delay)
	return time.Now().In(clock.Zone()).Truncate(time.Second)
}

// TestConcurrentPutsToSameKeyGetDistinctVersions 验证对同一 key 的并发写入
// 必须各自拿到唯一且递增的版本号。若版本号分配与落库不是原子的，
// 多个并发写会读到同一个“当前最大版本号”，从而拿到同一个版本号，
// 历史里的版本条数也会少于写入次数。
func TestConcurrentPutsToSameKeyGetDistinctVersions(t *testing.T) {
	v, err := engine.OpenWithClock(config.Config{Dir: t.TempDir(), Addr: ":0"}, slowClock{delay: 8 * time.Millisecond})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer v.Close()
	ctx := context.Background()

	const n = 8
	versions := make([]int64, n)
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func(i int) {
			defer wg.Done()
			<-start
			ver, err := v.Put(ctx, "concurrent", "v")
			if err != nil {
				t.Errorf("put %d: %v", i, err)
				return
			}
			versions[i] = ver.Version
		}(i)
	}
	close(start)
	wg.Wait()

	seen := make(map[int64]int, n)
	for _, vv := range versions {
		seen[vv]++
	}
	dup := 0
	for _, c := range seen {
		if c > 1 {
			dup += c
		}
	}
	if dup != 0 {
		t.Fatalf("concurrent puts to the same key must each get a distinct version number; %d of %d puts shared a version: %v", dup, n, seen)
	}
	hist, err := v.History(ctx, "concurrent")
	if err != nil {
		t.Fatalf("history: %v", err)
	}
	if len(hist) != n {
		t.Fatalf("history after %d concurrent puts want %d versions got %d", n, n, len(hist))
	}
}
