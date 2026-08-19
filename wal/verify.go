package wal

// Intact 判断记录的序列号是否单调不减，用于校验日志完整性。
func Intact(recs []Record) bool {
	var prev uint64
	for _, rec := range recs {
		if rec.Seq < prev {
			return false
		}
		prev = rec.Seq
	}
	return true
}

// Seqs 提取记录的序列号列表。
func Seqs(recs []Record) []uint64 {
	out := make([]uint64, 0, len(recs))
	for _, rec := range recs {
		out = append(out, rec.Seq)
	}
	return out
}
