package wal

import "encoding/json"

// DumpJSON 把记录列表序列化为 JSON 字节。
func DumpJSON(recs []Record) ([]byte, error) {
	return json.Marshal(recs)
}

// CountByOp 统计各操作类型出现的次数。
func CountByOp(recs []Record) map[string]int {
	out := map[string]int{}
	for _, rec := range recs {
		out[rec.Op]++
	}
	return out
}

// Count 返回记录总数。
func Count(recs []Record) int { return len(recs) }
