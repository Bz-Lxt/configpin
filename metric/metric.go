package metric

// Max 返回两个 64 位整数中的较大者。
func Max(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}

// Min 返回两个 64 位整数中的较小者。
func Min(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}
