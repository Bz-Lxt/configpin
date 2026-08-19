package digest

import "strings"

// NormalizeID 把任意字符串归一为小写十六进制形态：去空白、转小写、剔除非 hex 字符。
func NormalizeID(raw string) string {
	raw = strings.TrimSpace(strings.ToLower(raw))
	out := make([]byte, 0, len(raw))
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		if (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') {
			out = append(out, c)
		}
	}
	return string(out)
}

// PadHex 在字符串右侧补 '0' 直到长度达到 n，超长则截断到 n。
func PadHex(s string, n int) string {
	if len(s) >= n {
		return s[:n]
	}
	return s + strings.Repeat("0", n-len(s))
}

// Fingerprint 返回 key|version 摘要前 16 位，用于事件去重与展示。
func Fingerprint(key string, version int64) string {
	return Short(SumString(key+"|"+itoa(version)), 16)
}

func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
