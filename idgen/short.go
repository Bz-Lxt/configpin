package idgen

// IsHexish 判断字符串是否仅由十六进制字符组成且至少 8 位。
func IsHexish(s string) bool {
	if len(s) < 8 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return false
		}
	}
	return true
}
