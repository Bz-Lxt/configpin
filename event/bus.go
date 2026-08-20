package event

import "sync"

// Event 描述一次领域事件，用于运维页与审计。
type Event struct {
	Kind string
	ID   string
	Note string
}

// Bus 是固定容量的环形事件缓冲，并发安全。
type Bus struct {
	mu   sync.Mutex
	cap  int
	buf  []Event
	head int
}

// New 构造容量为 cap 的事件总线，cap 过小时回退到 64。
func New(cap int) *Bus {
	if cap < 4 {
		cap = 64
	}
	return &Bus{cap: cap, buf: make([]Event, 0, cap)}
}

// Publish 发布一条事件，缓冲满后按环形覆盖最旧。
func (b *Bus) Publish(ev Event) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if len(b.buf) < b.cap {
		b.buf = append(b.buf, ev)
		return
	}
	b.buf[b.head] = ev
	b.head = (b.head + 1) % b.cap
}

// List 返回按发布顺序排列的事件副本。
func (b *Bus) List() []Event {
	b.mu.Lock()
	defer b.mu.Unlock()
	if len(b.buf) < b.cap {
		out := make([]Event, len(b.buf))
		copy(out, b.buf)
		return out
	}
	out := make([]Event, 0, b.cap)
	out = append(out, b.buf[:b.head]...)
	out = append(out, b.buf[b.head:]...)
	return out
}

// Len 返回当前缓冲中的事件数。
func (b *Bus) Len() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.buf)
}
