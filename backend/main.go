package main

import (
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"realtime_chat/config"
	"realtime_chat/server"
)

func main() {
	configPath := flag.String("config", "config.yaml", "配置文件路径")
	flag.Parse()

	// 加载配置
	cfg, err := config.Load(*configPath)
	if err != nil {
		slog.Error("加载配置失败", "error", err)
		os.Exit(1)
	}

	// 配置日志
	setupLogging(cfg.Logging)

	slog.Info("realtime_chat 启动中...", "config", cfg.String())

	// 创建并启动 HTTP 服务器
	srv := server.New(cfg)

	// 优雅关闭
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		sig := <-sigCh
		slog.Info("收到信号，正在关闭服务...", "signal", sig)
		srv.Shutdown()
	}()

	if err := srv.Start(); err != nil {
		slog.Error("服务启动失败", "error", err)
		os.Exit(1)
	}

	slog.Info("服务已正常退出")
}

func setupLogging(cfg config.LoggingConfig) {
	level := slog.LevelInfo
	switch cfg.Level {
	case "debug":
		level = slog.LevelDebug
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	}

	opts := &slog.HandlerOptions{Level: level}

	var handler slog.Handler
	if cfg.Format == "json" {
		handler = slog.NewJSONHandler(os.Stdout, opts)
	} else {
		handler = slog.NewTextHandler(os.Stdout, opts)
	}

	slog.SetDefault(slog.New(handler))
}
