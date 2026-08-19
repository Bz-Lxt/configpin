package metric

import "sync"

// Counters 是按名称计数的并发安全计数器集合。
type Counters struct {
	mu sync.Mutex
	m  map[string]int64
}

// New 构造空计数器集合。
func New() *Counters { return &Counters{m: map[string]int64{}} }

// Add 给计数器加 n。
func (c *Counters) Add(name string, n int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.m[name] += n
}

// Get 读取计数器当前值。
func (c *Counters) Get(name string) int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.m[name]
}

// Snapshot 返回全部计数器的副本。
func (c *Counters) Snapshot() map[string]int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make(map[string]int64, len(c.m))
	for k, v := range c.m {
		out[k] = v
	}
	return out
}

// Reset 清空全部计数器。
func (c *Counters) Reset() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.m = map[string]int64{}
}
