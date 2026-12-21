package server

import (
	"fmt"
	"io/fs"
	"net/http"
	"strings"

	"github.com/vanadiry/seshat/core/config"
	"github.com/vanadiry/seshat/locales"
)

// servePage 把干净路径映射到 web-dist 下的 HTML 文件
func servePage(embedFS fs.FS) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		page := r.PathValue("page")
		if strings.HasSuffix(page, ".html") {
			p := strings.TrimSuffix(page, ".html")
			if p == "index" {
				http.Redirect(w, r, "/", http.StatusMovedPermanently)
				return
			}
			http.Redirect(w, r, "/"+p, http.StatusMovedPermanently)
			return
		}
		if embedFS == nil {
			writeError(w, r, http.StatusInternalServerError, locales.Get("errors.frontendNotEmbedded", nil))
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		http.ServeFileFS(w, r, embedFS, "web-dist/"+page+".html")
	}
}

// serveIndex 返回首页
func serveIndex(embedFS fs.FS) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			writeNotFound(w, r, locales.Get("errors.pageNotFound", nil))
			return
		}
		if embedFS == nil {
			writeError(w, r, http.StatusInternalServerError, locales.Get("errors.frontendNotEmbedded", nil))
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		http.ServeFileFS(w, r, embedFS, "web-dist/index.html")
	}
}

// serveAsset 返回静态资源
func serveAsset(embedFS fs.FS) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		http.ServeFileFS(w, r, embedFS, "web-dist/assets/"+r.PathValue("path"))
	}
}

func serveLocale(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("path")
	if !strings.HasSuffix(name, ".json") || strings.Contains(name, "/") {
		writeNotFound(w, r, locales.Get("errors.pageNotFound", nil))
		return
	}
	data, err := fs.ReadFile(locales.FS, name)
	if err != nil {
		writeNotFound(w, r, locales.Get("errors.pageNotFound", nil))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.Write(data)
}

// serveAppJS 注入运行时配置后再返回共享脚本
func serveAppJS(cfg *config.Config, embedFS fs.FS) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/javascript")
		w.Header().Set("Cache-Control", "no-cache")
		pref, err := config.LoadPreferences()
		if err != nil || pref == nil {
			pref = &config.DefaultPreferences
		}
		token := ""
		if cfg.Frontend.BackendURL != "" || cfg.Frontend.FallbackURL != "" {
			token = cfg.Access.Token
		}
		nextBackendURL := cfg.Frontend.NextBackendURL
		if nextBackendURL == "" {
			nextBackendURL = cfg.Frontend.BackendURL
		}
		nextFallbackURL := cfg.Frontend.NextFallbackURL
		if nextFallbackURL == "" {
			nextFallbackURL = cfg.Frontend.FallbackURL
		}
		fmt.Fprintf(w, "window.BACKEND_URL=%q;\nwindow.NEXT_BACKEND_URL=%q;\nwindow.SESHAT_LOCALE=%q;\nwindow.PREFER_LANG=%q;\nwindow.USERNAME=%q;\nwindow.SUBJECT_SORT=%q;\nwindow.AUTO_LINK_NAMES=%q;\nwindow.FALLBACK_URL=%q;\nwindow.NEXT_FALLBACK_URL=%q;\nwindow.SESHAT_HOME=%q;\nwindow.ACCESS_TOKEN=%q;\nwindow.API_TOKEN=%q;\nwindow.UPSTREAM_ENABLED=%t;\n", cfg.Frontend.BackendURL, nextBackendURL, locales.Current(), pref.PreferLang, pref.Username, pref.SubjectSort, pref.AutoLinkNames, cfg.Frontend.FallbackURL, nextFallbackURL, config.Dir(), token, cfg.Server.APIToken, cfg.Upstream.BaseURL != "")
		data, err := fs.ReadFile(embedFS, "web-dist/assets/app.min.js")
		if err != nil {
			writeError(w, r, http.StatusInternalServerError, locales.Get("errors.appBundleMissing", nil))
			return
		}
		w.Write(data)
	}
}
