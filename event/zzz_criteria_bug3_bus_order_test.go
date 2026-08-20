package event_test

// 运行命令：go test ./event -count=20 -race -run '^TestList' -v -timeout 240s

import (
	"strconv"
	"testing"

	"github.com/Bz-Lxt/configpin/event"
)

// publishN 向总线发布 n 条事件，Note 依次为 0..n-1 的十进制串。
func publishN(b *event.Bus, n int) {
	for i := 0; i < n; i++ {
		b.Publish(event.Event{Kind: "put", Note: strconv.Itoa(i)})
	}
}

// notes 把事件列表折叠为 Note 切片，便于断言顺序。
func notes(evs []event.Event) []string {
	out := make([]string, len(evs))
	for i, e := range evs {
		out[i] = e.Note
	}
	return out
}

// TestListPreservesPublishOrderAfterWrap 把容量 4 的总线写满后再多写一条，
// 最旧的事件被环形覆盖；List 仍须按发布先后返回保留住的事件。
func TestListPreservesPublishOrderAfterWrap(t *testing.T) {
	b := event.New(4)
	publishN(b, 5) // 写满后第 5 条覆盖最早的 0 号

	got := notes(b.List())
	// 容量 4，发布 5 条：0 号被覆盖，剩 1..4，须按 1,2,3,4 顺序。
	want := []string{"1", "2", "3", "4"}
	if len(got) != len(want) {
		t.Fatalf("List len = %d, want %d (got %v)", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("List[%d] = %q, want %q (got %v)", i, got[i], want[i], got)
		}
	}
}

// TestListOrderHoldsAcrossMultipleRotations 写入量远超容量，确保多轮环形覆盖后顺序仍稳定。
func TestListOrderHoldsAcrossMultipleRotations(t *testing.T) {
	b := event.New(8)
	publishN(b, 12) // 容量 8、写入 12：0..3 被覆盖，剩 4..11

	got := notes(b.List())
	want := []string{"4", "5", "6", "7", "8", "9", "10", "11"}
	if len(got) != len(want) {
		t.Fatalf("List len = %d, want %d (got %v)", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("List[%d] = %q, want %q (got %v)", i, got[i], want[i], got)
		}
	}
}
