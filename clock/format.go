package clock

import "time"

// Format 把时间格式化为秒级北京时间字符串，零值返回空串。
func Format(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("2006-01-02 15:04:05")
}

// Parse 把 Format 产出的字符串还原为北京时间，空串返回零值。
func Parse(s string) (time.Time, error) {
	if s == "" {
		return time.Time{}, nil
	}
	return time.ParseInLocation("2006-01-02 15:04:05", s, time.FixedZone("CST", int(Offset.Seconds())))
}

// Since 计算 now 相对 t 的间隔，任一为零值时返回 0。
func Since(now, t time.Time) time.Duration {
	if t.IsZero() || now.IsZero() {
		return 0
	}
	return now.Sub(t)
}

// AddSeconds 在 t 上加 sec 秒，sec 为 0 时原样返回。
func AddSeconds(t time.Time, sec int) time.Time {
	if sec == 0 {
		return t
	}
	return t.Add(time.Duration(sec) * time.Second)
}

// BeforeInclusive 判断 a 是否不晚于 b。
func BeforeInclusive(a, b time.Time) bool {
	if a.IsZero() || b.IsZero() {
		return false
	}
	return !a.After(b)
}

// Zone 返回北京时间的固定时区。
func Zone() *time.Location {
	return time.FixedZone("CST", int(Offset.Seconds()))
}
