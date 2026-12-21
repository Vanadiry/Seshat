// Package config 管理 TOML 配置文件读取、写入和默认值
package config

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/pelletier/go-toml/v2"

	"github.com/vanadiry/seshat/core/store"
	"github.com/vanadiry/seshat/locales"
)

type ServerConfig struct {
	BindAddr         string `toml:"bind_addr"`
	APIToken         string `toml:"api_token"`
	Port             int    `toml:"port"`
	ConcurrencyInfo  int    `toml:"concurrency_info"`
	ConcurrencyImage int    `toml:"concurrency_image"`
	DataHome         string `toml:"data_home"`
	LogLevel         string `toml:"log_level"`
}

type UpstreamConfig struct {
	BaseURL     string `toml:"base_url"`
	NextBaseURL string `toml:"next_base_url"`
	UserAgent   string `toml:"user_agent"`
}

// ProxyConfig 上游拉取使用的 HTTP 代理，host 为空则不启用
type ProxyConfig struct {
	Host string `toml:"host"`
	Port int    `toml:"port"`
}

type FrontendConfig struct {
	BackendURL      string `toml:"backend_url"`
	FallbackURL     string `toml:"fallback_url"`
	NextBackendURL  string `toml:"next_backend_url"`
	NextFallbackURL string `toml:"next_fallback_url"`
}

type AccessConfig struct {
	Token string `toml:"bangumi_access_token"`
}

type Config struct {
	Server   ServerConfig   `toml:"server"`
	Upstream UpstreamConfig `toml:"upstream"`
	Proxy    ProxyConfig    `toml:"proxy"`
	Frontend FrontendConfig `toml:"frontend"`
	Access   AccessConfig   `toml:"access"`
}

// ProxyURL 返回配置的代理地址，未配置或不合法则返回 nil
func (c *Config) ProxyURL() *url.URL {
	if c.Proxy.Host == "" || c.Proxy.Port < 1 || c.Proxy.Port > 65535 {
		return nil
	}
	return &url.URL{
		Scheme: "http",
		Host:   net.JoinHostPort(c.Proxy.Host, strconv.Itoa(c.Proxy.Port)),
	}
}

func Dir() string {
	if d := os.Getenv("SESHAT_HOME"); d != "" {
		return d
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".vSoft", "Seshat")
}

func Path() string { return filepath.Join(Dir(), "config.toml") }

// Load 读取 config.toml；不存在时按 default.go 生成一份
func Load() (*Config, error) {
	path := Path()
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			// 首次创建时生成一次 API 令牌，之后不再修改配置文件
			data = []byte(defaultConfigWithToken())
			if err := os.MkdirAll(Dir(), 0o755); err != nil {
				fmt.Fprintf(os.Stderr, "%s\n", locales.Get("config.createDirFailed", map[string]any{"detail": err}))
			} else if err := store.WriteAtomic(path, data, 0o644); err != nil {
				fmt.Fprintf(os.Stderr, "%s\n", locales.Get("config.writeDefaultFailed", map[string]any{"detail": err}))
			}
		} else {
			return nil, fmt.Errorf("%s", locales.Get("config.readFailed", map[string]any{"detail": err}))
		}
	}
	var cfg Config
	if err := toml.Unmarshal(store.TrimBOM(data), &cfg); err != nil {
		return nil, fmt.Errorf("%s", locales.Get("config.parseFailed", map[string]any{"detail": err}))
	}
	return &cfg, nil
}

// defaultConfigWithToken 在默认配置里填入一个随机令牌
func defaultConfigWithToken() string {
	template := defaultConfigTemplate()
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return template
	}
	token := hex.EncodeToString(b)
	return strings.Replace(
		template,
		`api_token = ""`,
		fmt.Sprintf("api_token = %q", token),
		1,
	)
}

// Validate 校验会影响程序正常运行的字段，返回全部错误
func (c *Config) Validate() []string {
	var errs []string
	if c.Server.BindAddr == "" {
		errs = append(errs, locales.Get("config.bindAddrEmpty", nil))
	}
	if c.Server.Port < 1 || c.Server.Port > 65535 {
		errs = append(errs, locales.Get("config.portRange", map[string]any{"value": c.Server.Port}))
	}
	if c.Server.ConcurrencyInfo < 1 {
		errs = append(errs, locales.Get("config.concurrencyInfoMin", map[string]any{"value": c.Server.ConcurrencyInfo}))
	}
	if c.Server.ConcurrencyImage < 1 {
		errs = append(errs, locales.Get("config.concurrencyImageMin", map[string]any{"value": c.Server.ConcurrencyImage}))
	}
	if strings.Contains(c.Server.BindAddr, "://") || strings.Contains(c.Server.BindAddr, "/") {
		errs = append(errs, locales.Get("config.bindAddrScheme", nil))
	} else if _, _, err := net.SplitHostPort(c.Server.BindAddr); err == nil {
		errs = append(errs, locales.Get("config.bindAddrPort", nil))
	}
	if strings.Count(c.Server.BindAddr, ":") > 1 && !strings.HasPrefix(c.Server.BindAddr, "[") {
		errs = append(errs, locales.Get("config.bindAddrIPv6", nil))
	}
	if c.Server.DataHome != "" {
		if st, err := os.Stat(c.Server.DataHome); err == nil && !st.IsDir() {
			errs = append(errs, locales.Get("config.dataHomeNotDir", nil))
		}
	}
	if c.Proxy.Host == "" && c.Proxy.Port != 0 {
		errs = append(errs, locales.Get("config.proxyPortWithoutHost", nil))
	} else if c.Proxy.Host != "" && (c.Proxy.Port < 1 || c.Proxy.Port > 65535) {
		errs = append(errs, locales.Get("config.proxyPortRange", map[string]any{"value": c.Proxy.Port}))
	}
	if c.Upstream.BaseURL != "" && !validHTTPURL(c.Upstream.BaseURL) {
		errs = append(errs, locales.Get("config.invalidHTTPURL", map[string]any{"field": "upstream.base_url"}))
	}
	if c.Upstream.NextBaseURL != "" && !validHTTPURL(c.Upstream.NextBaseURL) {
		errs = append(errs, locales.Get("config.invalidHTTPURL", map[string]any{"field": "upstream.next_base_url"}))
	}
	if c.Frontend.BackendURL != "" && !validHTTPURL(c.Frontend.BackendURL) {
		errs = append(errs, locales.Get("config.invalidHTTPURL", map[string]any{"field": "frontend.backend_url"}))
	}
	if c.Frontend.FallbackURL != "" && !validHTTPURL(c.Frontend.FallbackURL) {
		errs = append(errs, locales.Get("config.invalidHTTPURL", map[string]any{"field": "frontend.fallback_url"}))
	}
	if c.Frontend.NextBackendURL != "" && !validHTTPURL(c.Frontend.NextBackendURL) {
		errs = append(errs, locales.Get("config.invalidHTTPURL", map[string]any{"field": "frontend.next_backend_url"}))
	}
	if c.Frontend.NextFallbackURL != "" && !validHTTPURL(c.Frontend.NextFallbackURL) {
		errs = append(errs, locales.Get("config.invalidHTTPURL", map[string]any{"field": "frontend.next_fallback_url"}))
	}
	return errs
}

// validHTTPURL 判断是否为可用的 http/https 地址
func validHTTPURL(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return false
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return false
	}
	return u.Host != ""
}

// Warnings 返回不致命、但会影响部分功能的配置问题
func (c *Config) Warnings() []string {
	w := []string{}
	if c.Upstream.BaseURL == "" {
		w = append(w, locales.Get("config.warnBaseURL", nil))
	}
	if c.Upstream.NextBaseURL == "" {
		w = append(w, locales.Get("config.warnNextBaseURL", nil))
	}
	if c.Upstream.UserAgent == "" {
		w = append(w, locales.Get("config.warnUserAgent", nil))
	}
	if strings.TrimSpace(c.Server.APIToken) == "" {
		if isLoopbackBind(c.Server.BindAddr) {
			w = append(w, locales.Get("config.warnAPITokenLoopback", nil))
		} else {
			w = append(w, locales.Get("config.warnAPITokenLAN", nil))
		}
	}
	switch strings.ToLower(strings.TrimSpace(c.Server.LogLevel)) {
	case "", "debug", "info", "warn", "warning", "error":
	default:
		w = append(w, locales.Get("config.warnLogLevel", map[string]any{"value": strconv.Quote(c.Server.LogLevel)}))
	}
	return w
}

// isLoopbackBind 判断监听地址是否只对本机开放
func isLoopbackBind(addr string) bool {
	addr = strings.TrimSpace(addr)
	if host, _, err := net.SplitHostPort(addr); err == nil {
		addr = host
	}
	addr = strings.Trim(addr, "[]")
	if addr == "" {
		return false
	}
	if strings.EqualFold(addr, "localhost") {
		return true
	}
	ip := net.ParseIP(addr)
	return ip != nil && ip.IsLoopback()
}

// BuildConfigKV 返回 config.toml 当前值的纯 KV，token 非空显示掩码
func (c *Config) BuildConfigKV() map[string]any {
	token := c.Access.Token
	if len(token) > 6 {
		token = token[:3] + "***" + token[len(token)-3:]
	} else if token != "" {
		token = "***"
	}
	return map[string]any{
		"bind_addr":            c.Server.BindAddr,
		"port":                 c.Server.Port,
		"concurrency_info":     c.Server.ConcurrencyInfo,
		"concurrency_image":    c.Server.ConcurrencyImage,
		"data_home":            c.Server.DataHome,
		"log_level":            c.Server.LogLevel,
		"base_url":             c.Upstream.BaseURL,
		"next_base_url":        c.Upstream.NextBaseURL,
		"user_agent":           c.Upstream.UserAgent,
		"proxy_host":           c.Proxy.Host,
		"proxy_port":           c.Proxy.Port,
		"backend_url":          c.Frontend.BackendURL,
		"fallback_url":         c.Frontend.FallbackURL,
		"next_backend_url":     c.Frontend.NextBackendURL,
		"next_fallback_url":    c.Frontend.NextFallbackURL,
		"bangumi_access_token": token,
	}
}

func (c *Config) DataDir() string {
	if c.Server.DataHome != "" {
		return c.Server.DataHome
	}
	return filepath.Join(Dir(), "data")
}

func (c *Config) TrackerDir() string { return filepath.Join(Dir(), "tracker") }
