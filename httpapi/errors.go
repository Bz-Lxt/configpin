package httpapi

import (
	"encoding/json"
	"io"
	"net/http"
)

// errText 把错误转为简短文本，nil 返回 "ok"。
func errText(err error) string {
	if err == nil {
		return "ok"
	}
	return err.Error()
}

// readJSON 把请求体解码到 out，空体视为零值不报错。
func readJSON(r *http.Request, out any) error {
	if err := json.NewDecoder(r.Body).Decode(out); err != nil && err != io.EOF {
		return err
	}
	return nil
}

// methodGuard 限制请求方法，非法方法返回 405。
func methodGuard(w http.ResponseWriter, r *http.Request, allowed string) bool {
	if r.Method != allowed {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method"})
		return false
	}
	return true
}
