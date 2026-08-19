package metric

// Ratio 返回 ok 占 all 的比例，all 为非正数时返回 0。
func Ratio(ok, all int64) float64 {
	if all <= 0 {
		return 0
	}
	return float64(ok) / float64(all)
}

// Sum 返回计数器副本中若干名称之和。
func Sum(m map[string]int64, names ...string) int64 {
	var n int64
	for _, name := range names {
		n += m[name]
	}
	return n
}
