package textutil

import "strings"

// PadRight 在右侧补空格直到长度达到 n，超长原样返回。
func PadRight(s string, n int) string {
	if len(s) >= n {
		return s
	}
	return s + strings.Repeat(" ", n-len(s))
}

// PadLeft 在左侧补 fill 字符直到长度达到 n。
func PadLeft(s string, n int, fill byte) string {
	if len(s) >= n {
		return s
	}
	return strings.Repeat(string(fill), n-len(s)) + s
}
