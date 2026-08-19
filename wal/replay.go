package wal

// FilterOp 返回操作类型等于 op 的记录。
func FilterOp(recs []Record, op string) []Record {
	out := make([]Record, 0, len(recs))
	for _, rec := range recs {
		if rec.Op == op {
			out = append(out, rec)
		}
	}
	return out
}

// LastSeq 返回记录列表中最大的序列号，空列表返回 0。
func LastSeq(recs []Record) uint64 {
	var n uint64
	for _, rec := range recs {
		if rec.Seq > n {
			n = rec.Seq
		}
	}
	return n
}

// Ops 返回记录中出现过的全部操作类型，按出现顺序去重。
func Ops(recs []Record) []string {
	seen := make(map[string]struct{}, len(recs))
	out := make([]string, 0, len(recs))
	for _, rec := range recs {
		if _, ok := seen[rec.Op]; ok {
			continue
		}
		seen[rec.Op] = struct{}{}
		out = append(out, rec.Op)
	}
	return out
}
