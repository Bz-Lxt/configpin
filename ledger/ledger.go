package ledger

// CountKind 统计指定类型的审计记录数。
func CountKind(items []Entry, kind string) int {
	n := 0
	for _, it := range items {
		if it.Kind == kind {
			n++
		}
	}
	return n
}

// FilterKind 返回指定类型的审计记录。
func FilterKind(items []Entry, kind string) []Entry {
	out := make([]Entry, 0, len(items))
	for _, it := range items {
		if it.Kind == kind {
			out = append(out, it)
		}
	}
	return out
}

// LastNote 返回最近一条审计记录的备注，空返回空串。
func LastNote(items []Entry) string {
	if len(items) == 0 {
		return ""
	}
	return items[len(items)-1].Note
}
