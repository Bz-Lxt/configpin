package httpapi

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"

	"github.com/Bz-Lxt/configpin/types"
	"github.com/Bz-Lxt/configpin/web"
)

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]string{"status": "ok"})
}

// handleKV 处理：
//   GET    /v1/kv             列出全部 key
//   GET    /v1/kv?key=K       读取当前生效版本
//   GET    /v1/kv?key=K&history=1 列出版本历史
//   POST   /v1/kv             写入新版本 {key,value}
func (s *Server) handleKV(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		key := r.URL.Query().Get("key")
		if key == "" {
			items, err := s.vault.Keys(r.Context())
			if err != nil {
				writeJSON(w, 500, map[string]string{"error": err.Error()})
				return
			}
			writeJSON(w, 200, items)
			return
		}
		if r.URL.Query().Has("history") {
			versions, err := s.vault.History(r.Context(), key)
			if err != nil {
				writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
				return
			}
			writeJSON(w, 200, versions)
			return
		}
		got, err := s.vault.Get(r.Context(), key)
		if err != nil {
			writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, got)
	case http.MethodPost:
		var in struct {
			Key   string `json:"key"`
			Value string `json:"value"`
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil && err != io.EOF {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		got, err := s.vault.Put(r.Context(), in.Key, in.Value)
		if err != nil {
			writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 201, got)
	default:
		writeJSON(w, 405, map[string]string{"error": "method"})
	}
}

// handlePin 钉住版本 {key,version}。
func (s *Server) handlePin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, 405, map[string]string{"error": "method"})
		return
	}
	var in struct {
		Key     string `json:"key"`
		Version int64  `json:"version"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil && err != io.EOF {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	if err := s.vault.Pin(r.Context(), in.Key, in.Version); err != nil {
		writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]string{"status": "pinned", "key": in.Key, "version": strconv.FormatInt(in.Version, 10)})
}

// handleRollback 回滚到版本 {key,version}。
func (s *Server) handleRollback(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, 405, map[string]string{"error": "method"})
		return
	}
	var in struct {
		Key     string `json:"key"`
		Version int64  `json:"version"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil && err != io.EOF {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	if err := s.vault.Rollback(r.Context(), in.Key, in.Version); err != nil {
		writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]string{"status": "rolled", "key": in.Key, "version": strconv.FormatInt(in.Version, 10)})
}

// handleIndex 在 / 返回 embed.FS 内嵌的运维页。
func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(web.Raw)
}

// statusOf 把领域错误映射为 HTTP 状态码。
func statusOf(err error) int {
	switch err {
	case types.ErrInvalid:
		return 400
	case types.ErrNotFound:
		return 404
	case types.ErrConflict, types.ErrQuota:
		return 409
	case types.ErrCanceled:
		return 499
	case types.ErrGone:
		return 410
	default:
		return 500
	}
}
