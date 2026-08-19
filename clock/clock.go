package clock

import (
	"sync"
	"time"
)

// Offset 是北京时间相对 UTC 的固定偏移（GMT+8）。
const Offset = 8 * time.Hour

// Clock 抽象时间来源，便于在测试中注入可控时钟。
type Clock interface{ Now() time.Time }

// Beijing 返回北京时间（固定时区 GMT+8），秒级截断。
type Beijing struct{}

func (Beijing) Now() time.Time {
	return time.Now().In(time.FixedZone("CST", int(Offset.Seconds()))).Truncate(time.Second)
}

// Fixed 返回恒定时间，用于需要稳定时间戳的场景。
type Fixed struct{ T time.Time }

func (f Fixed) Now() time.Time { return f.T }

// Step 每次调用推进固定步长，用于并发测试中产生单调且不冲突的时间戳。
type Step struct {
	mu   sync.Mutex
	next time.Time
	step time.Duration
}

// NewStep 构造一个从 start 开始、每次推进 step 的时钟。
func NewStep(start time.Time, step time.Duration) *Step {
	if step <= 0 {
		step = time.Second
	}
	return &Step{next: start, step: step}
}

func (s *Step) Now() time.Time {
	s.mu.Lock()
	defer s.mu.Unlock()
	cur := s.next
	s.next = s.next.Add(s.step)
	return cur
}

// Of 把可选 Clock 归一为非空实例，nil 退化为 Beijing。
func Of(clk Clock) Clock {
	if clk == nil {
		return Beijing{}
	}
	return clk
}
