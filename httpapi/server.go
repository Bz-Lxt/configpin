package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/Bz-Lxt/configpin/engine"
	"github.com/Bz-Lxt/configpin/web"
)

// Server 把领域引擎暴露为 HTTP 服务并挂载 embed.FS 运维页。
type Server struct {
	vault *engine.Vault
	addr  string
	http  *http.Server
}

// New 构造服务并注册全部路由。addr 为空时回退到 :8080。
func New(v *engine.Vault, addr string) *Server {
	if addr == "" {
		addr = ":8080"
	}
	s := &Server{vault: v, addr: addr}
	mux := http.NewServeMux()
	mux.HandleFunc("/health", s.handleHealth)
	mux.HandleFunc("/v1/kv", s.handleKV)
	mux.HandleFunc("/v1/keys", s.handleKeys)
	mux.HandleFunc("/v1/history", s.handleHistory)
	mux.HandleFunc("/v1/pin", s.handlePin)
	mux.HandleFunc("/v1/rollback", s.handleRollback)
	mux.HandleFunc("/v1/unpin", s.handleUnpin)
	mux.HandleFunc("/v1/stats", s.handleStats)
	mux.HandleFunc("/", s.handleIndex)
	s.http = &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	return s
}

// ListenAndServe 启动 HTTP 服务。
func (s *Server) ListenAndServe() error { return s.http.ListenAndServe() }

// Shutdown 优雅关闭。
func (s *Server) Shutdown(ctx context.Context) error { return s.http.Shutdown(ctx) }

// Handler 返回底层 mux，供测试直接驱动。
func (s *Server) Handler() http.Handler { return s.http.Handler }

// OpsHTML 返回运维页 HTML。优先用 embed.FS 内嵌内容。
func OpsHTML() string { return web.HTML() }

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
