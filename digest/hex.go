package digest

import (
	"encoding/hex"
	"fmt"
	"strings"
)

// Encode 把字节流编码为小写十六进制字符串。
func Encode(b []byte) string { return hex.EncodeToString(b) }

// Decode 把十六进制字符串解码为字节流，长度必须为偶数。
func Decode(s string) ([]byte, error) {
	s = strings.TrimSpace(strings.ToLower(s))
	if len(s)%2 != 0 {
		return nil, fmt.Errorf("odd hex length")
	}
	return hex.DecodeString(s)
}

// Short 截取字符串前 n 个字符，n 为非正数时原样返回。
func Short(s string, n int) string {
	if n <= 0 || len(s) <= n {
		return s
	}
	return s[:n]
}

// EqualFold 去除两端空白后做大小写不敏感比较。
func EqualFold(a, b string) bool {
	return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
}
