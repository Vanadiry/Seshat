package main

import (
	"fmt"
	"io/fs"
	stdlog "log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/vanadiry/seshat/core/config"
	"github.com/vanadiry/seshat/core/events"
	"github.com/vanadiry/seshat/core/log"
	"github.com/vanadiry/seshat/core/server"
	"github.com/vanadiry/seshat/locales"
)

func openBrowser(url string) {
	var cmd string
	switch runtime.GOOS {
	case "darwin":
		cmd = "open"
	case "linux":
		cmd = "xdg-open"
	case "windows":
		cmd = "cmd"
	default:
		return
	}
	args := []string{url}
	if cmd == "cmd" {
		args = []string{"/c", "start", url}
	}
	exec.Command(cmd, args...).Start()
}

// runSeshat 初始化配置并启动服务，返回用于优雅关闭的 http.Server
func runSeshat() (*http.Server, string) {
	config.InitLanguage()
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "SESHAT_ERROR=%s\n", locales.Get("startup.configInvalid", nil))
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if errs := cfg.Validate(); len(errs) > 0 {
		// SESHAT_ERROR=<标题> 指定错误页标题，其余行作为正文
		fmt.Fprintf(os.Stderr, "SESHAT_ERROR=%s\n", locales.Get("startup.configInvalid", nil))
		for _, e := range errs {
			fmt.Fprintln(os.Stderr, e)
		}
		os.Exit(1)
	}

	dd := cfg.DataDir()
	if err := os.MkdirAll(dd, 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "SESHAT_ERROR=%s\n", locales.Get("startup.dataDirUnavailable", nil))
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := os.MkdirAll(cfg.TrackerDir(), 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "SESHAT_ERROR=%s\n", locales.Get("startup.trackerDirUnavailable", nil))
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	log.Init(filepath.Join(config.Dir(), "logs"), cfg.Server.LogLevel)
	log.Info("Starting Seshat...")
	events.InitBus()
	server.EnsureExcludeFile()
	for _, w := range cfg.Warnings() {
		events.Bus.Warn(w)
	}

	frontendFS := fs.FS(webFS)
	if os.Getenv("SESHAT_DEV") == "1" {
		// 开发模式从 web-dist 读取前端，避免每次修改都重新编译 Go
		frontendFS = os.DirFS(".")
	}
	router := server.New(cfg, frontendFS)

	addr := fmt.Sprintf("%s:%d", cfg.Server.BindAddr, cfg.Server.Port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "SESHAT_ERROR=%s\n", locales.Get("startup.listenFailed", nil))
		fmt.Fprintln(os.Stderr, fmt.Sprintf("%s: %v", addr, err))
		os.Exit(1)
	}
	actual := ln.Addr().String()

	// 向 Tauri 报告实际监听地址
	fmt.Fprintf(os.Stdout, "SESHAT_ADDR=%s\n", actual)

	srv := &http.Server{Addr: actual, Handler: router}
	go func() {
		defer func() {
			if r := recover(); r != nil {
				stdlog.Printf("server goroutine panic: %v", r)
			}
		}()
		log.Info("listening", "addr", actual)
		if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
			stdlog.Fatal(err)
		}
	}()

	return srv, actual
}
