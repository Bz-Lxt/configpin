package config

import (
	"fmt"
	"os"
	"strings"
)

// Config 描述配置钉住库的运行参数。
type Config struct {
	Dir  string
	Addr string
	Web  string
}

// FromEnv 用环境变量覆盖 base 中的字段，返回新的配置。
func FromEnv(base Config) Config {
	p := envPrefix()
	if v := os.Getenv(p + "_DIR"); v != "" {
		base.Dir = v
	}
	if v := os.Getenv(p + "_ADDR"); v != "" {
		base.Addr = v
	}
	if v := os.Getenv(p + "_WEB"); v != "" {
		base.Web = v
	}
	return base
}

// Normalize 填充默认值并做基本校验。
func Normalize(c Config) (Config, error) {
	if strings.TrimSpace(c.Dir) == "" {
		c.Dir = "data"
	}
	if strings.TrimSpace(c.Addr) == "" {
		c.Addr = ":8080"
	}
	if strings.TrimSpace(c.Web) == "" {
		c.Web = "web"
	}
	if !strings.Contains(c.Addr, ":") {
		return c, fmt.Errorf("addr must include port")
	}
	if !ValidDir(c.Dir) {
		return c, fmt.Errorf("invalid dir %q", c.Dir)
	}
	return c, nil
}

func envPrefix() string {
	return strings.ToUpper(strings.ReplaceAll("configpin", "-", "_"))
}
