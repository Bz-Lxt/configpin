package httpapi

import "net/http"

// queryDefault 读取查询参数，空则返回 fallback。
func queryDefault(r *http.Request, key, fallback string) string {
	v := r.URL.Query().Get(key)
	if v == "" {
		return fallback
	}
	return v
}

// queryBool 读取查询参数并按 "1"/"true"/"yes" 判定为真。
func queryBool(r *http.Request, key string) bool {
	switch v := r.URL.Query().Get(key); v {
	case "1", "true", "TRUE", "yes", "Yes":
		return true
	default:
		return false
	}
}
