package server

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"realtime_chat/config"
	"realtime_chat/handler"
	"realtime_chat/session"
)

// Server HTTP 服务器
type Server struct {
	cfg    *config.Config
	http   *http.Server
	mgr    *session.Manager
	closed chan struct{}
}

// New 创建服务器实例
func New(cfg *config.Config) *Server {
	mgr := session.NewManager(cfg.Session)
	wsHandler := handler.New(cfg, mgr)

	mux := http.NewServeMux()
	mux.HandleFunc("/ws/chat", wsHandler.Handle)
	mux.HandleFunc("/api/health", healthHandler(mgr))
	mux.HandleFunc("/api/voices", voicesHandler(cfg))

	// 静态文件服务（生产模式：后端直接托管前端构建产物）
	if cfg.Frontend.ServeStatic {
		staticDir := cfg.Frontend.GetStaticDir()
		if _, err := os.Stat(staticDir); err == nil {
			mux.HandleFunc("/", spaFileServer(staticDir))
			slog.Info("前端静态文件托管已启用", "dir", staticDir)
		} else {
			slog.Warn("前端静态文件目录不存在，跳过托管", "dir", staticDir, "error", err)
		}
	}

	// CORS 中间件包装
	corsMux := CORSMiddleware(mux)
	logMux := LoggingMiddleware(corsMux)

	return &Server{
		cfg: cfg,
		http: &http.Server{
			Addr:         cfg.Server.ListenAddr(),
			Handler:      logMux,
			ReadTimeout:  time.Duration(cfg.Server.ReadTimeout) * time.Second,
			WriteTimeout: time.Duration(cfg.Server.WriteTimeout) * time.Second,
		},
		mgr:    mgr,
		closed: make(chan struct{}),
	}
}

// Start 启动服务器
func (s *Server) Start() error {
	if s.cfg.Server.UseTLS && s.cfg.Server.CertFile != "" && s.cfg.Server.KeyFile != "" {
		slog.Info("HTTPS 服务启动", "addr", s.cfg.Server.ListenAddr())
		return s.http.ListenAndServeTLS(s.cfg.Server.CertFile, s.cfg.Server.KeyFile)
	}
	slog.Info("HTTP 服务启动", "addr", s.cfg.Server.ListenAddr())
	return s.http.ListenAndServe()
}

// Shutdown 优雅关闭
func (s *Server) Shutdown() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	slog.Info("正在关闭 HTTP 服务器...")
	if err := s.http.Shutdown(ctx); err != nil {
		slog.Error("HTTP 关闭失败", "error", err)
	}

	s.mgr.Shutdown()
	close(s.closed)
}

func healthHandler(mgr *session.Manager) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok","service":"realtime_chat","sessions":` +
			mgr.CountStr() + `}`))
	}
}

func voicesHandler(cfg *config.Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		// 简单返回支持的音色列表
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"voices":[{"value":"female","label":"女声"},{"value":"male","label":"男声"}]}`))
	}
}

// spaFileServer 创建 SPA 静态文件服务（Vue Router history 模式）
// 如果请求的文件存在则直接返回；否则返回 index.html（SPA fallback）
func spaFileServer(root string) http.HandlerFunc {
	fs := http.FileServer(http.Dir(root))

	return func(w http.ResponseWriter, r *http.Request) {
		// 尝试打开请求的文件
		urlPath := r.URL.Path
		if urlPath == "/" {
			urlPath = "/index.html"
		}

		fullPath := filepath.Join(root, filepath.Clean(urlPath))

		// 安全检查：确保路径在 root 目录内
		rel, err := filepath.Rel(root, fullPath)
		if err != nil || strings.HasPrefix(rel, "..") {
			// 路径越界，返回 index.html
			r.URL.Path = "/index.html"
			fs.ServeHTTP(w, r)
			return
		}

		// 如果文件存在，直接服务
		if info, err := os.Stat(fullPath); err == nil && !info.IsDir() {
			fs.ServeHTTP(w, r)
			return
		}

		// 文件不存在 → SPA fallback: 返回 index.html
		r.URL.Path = "/index.html"
		fs.ServeHTTP(w, r)
	}
}
