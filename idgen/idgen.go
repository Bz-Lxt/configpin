package idgen

import (
	"fmt"
	"sync/atomic"

	"github.com/Bz-Lxt/configpin/clock"
	"github.com/Bz-Lxt/configpin/digest"
)

var seq uint64

// Next 返回前缀加时间戳加自增序列的稳定摘要，作为 key 或事件标识。
func Next(prefix string, clk clock.Clock) string {
	clk = clock.Of(clk)
	n := atomic.AddUint64(&seq, 1)
	raw := fmt.Sprintf("%s|%s|%d", prefix, clock.Format(clk.Now()), n)
	return digest.SumString(raw)
}

// Short 取摘要前 16 位用于展示。
func Short(id string) string { return digest.Short(id, 16) }

// Stamp 生成带时间戳的版本标记。
func Stamp(prefix string, clk clock.Clock) string {
	clk = clock.Of(clk)
	return fmt.Sprintf("%s-%s", prefix, clock.Format(clk.Now()))
}
