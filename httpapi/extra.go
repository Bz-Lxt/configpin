package httpapi

import (
	"net/http"
	"strconv"

	"github.com/Bz-Lxt/configpin/event"
)

// handleKeys 列出全部 key。
func (s *Server) handleKeys(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, 405, map[string]string{"error": "method"})
		return
	}
	items, err := s.vault.Keys(r.Context())
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, items)
}

// handleHistory 列出 key 的版本历史，兼容 ?key=K&limit=N。
func (s *Server) handleHistory(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, 405, map[string]string{"error": "method"})
		return
	}
	key := r.URL.Query().Get("key")
	if key == "" {
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		versions, err := s.vault.RecentVersions(r.Context(), limit)
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, versions)
		return
	}
	versions, err := s.vault.History(r.Context(), key)
	if err != nil {
		writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, versions)
}

// handleStats 返回计数器与事件快照。
func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, 405, map[string]string{"error": "method"})
		return
	}
	writeJSON(w, 200, map[string]any{
		"counters": s.vault.Stats(),
		"events":   s.vault.Events(),
		"recent":   event.CountByKind(s.vault.Events()),
	})
}

// handleUnpin 解除钉住。
func (s *Server) handleUnpin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, 405, map[string]string{"error": "method"})
		return
	}
	var in struct {
		Key string `json:"key"`
	}
	if err := readJSON(r, &in); err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	if err := s.vault.Unpin(r.Context(), in.Key); err != nil {
		writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]string{"status": "unpinned", "key": in.Key})
}
