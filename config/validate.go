package config

import "strings"

// ValidDir 判断目录字符串是否可用（非空、非根、无空字节）。
func ValidDir(dir string) bool {
	dir = strings.TrimSpace(dir)
	if dir == "" || dir == "/" {
		return false
	}
	return !strings.Contains(dir, "\x00")
}

// ValidAddr 判断监听地址是否形如 host:port。
func ValidAddr(addr string) bool {
	return strings.Contains(addr, ":") && !strings.Contains(addr, " ")
}

// ValidKey 判断配置键是否合法（去空白后非空且无换行）。
func ValidKey(k string) bool {
	k = strings.TrimSpace(k)
	if k == "" || len(k) > 256 {
		return false
	}
	return !strings.ContainsAny(k, "\r\n\x00")
}
