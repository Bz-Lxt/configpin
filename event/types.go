package event

// 领域事件类型常量。
const (
	KindPut      = "put"
	KindPin      = "pin"
	KindRollback = "rollback"
	KindReplay   = "replay"
)

// KnownKind 判断事件类型是否已知。
func KnownKind(kind string) bool {
	switch kind {
	case KindPut, KindPin, KindRollback, KindReplay:
		return true
	default:
		return false
	}
}

// CountByKind 统计各类型事件数量。
func CountByKind(evs []Event) map[string]int {
	out := map[string]int{}
	for _, ev := range evs {
		out[ev.Kind]++
	}
	return out
}
