// Package main 是 configpin 服务的薄封装入口：归一化配置、打开库、挂载 HTTP 并监听信号优雅退出。
package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/Bz-Lxt/configpin/config"
	"github.com/Bz-Lxt/configpin/engine"
	"github.com/Bz-Lxt/configpin/httpapi"
)

func main() {
	var (
		dir  = flag.String("data", "data", "data directory")
		addr = flag.String("addr", ":8080", "listen address")
	)
	flag.Parse()
	cfg, err := config.Normalize(config.FromEnv(config.Config{Dir: *dir, Addr: *addr}))
	if err != nil {
		log.Fatal(err)
	}
	v, err := engine.Open(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer v.Close()
	srv := httpapi.New(v, cfg.Addr)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		_ = srv.Shutdown(context.Background())
	}()
	log.Printf("configpin listen %s data=%s", cfg.Addr, cfg.Dir)
	if err := srv.ListenAndServe(); err != nil {
		log.Print(err)
	}
}
