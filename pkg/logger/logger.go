package logger

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"strings"
	"sync"
	"time"

	"wxdown-webserver-v3/config"
)

var (
	mu      sync.RWMutex
	current *slog.Logger
)

// Init 初始化全局日志器。重复调用会覆盖旧实例。
func Init(cfg config.LogConfig, serverMode string) (func() error, error) {
	level := parseLevel(cfg.Level)

	var w io.Writer = os.Stdout
	var closeFn func() error = func() error { return nil }
	if strings.TrimSpace(cfg.File) != "" {
		// 如果配置了轮转参数，则启用轻量轮转；否则直接追加写文件
		if cfg.MaxSize > 0 || cfg.MaxBackups > 0 || cfg.MaxAge > 0 {
			rw, err := newRotatingFileWriter(cfg.File, cfg.MaxSize, cfg.MaxBackups, cfg.MaxAge)
			if err != nil {
				return nil, err
			}
			w = rw
			closeFn = rw.Close
		} else {
			f, err := os.OpenFile(cfg.File, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
			if err != nil {
				return nil, err
			}
			w = f
			closeFn = f.Close
		}
	}

	// debug 模式更适合人读；release 更适合机器采集
	isDebug := strings.EqualFold(serverMode, "debug")
	var handler slog.Handler
	opts := &slog.HandlerOptions{Level: level, AddSource: isDebug}
	if isDebug {
		handler = slog.NewTextHandler(w, opts)
	} else {
		handler = slog.NewJSONHandler(w, opts)
	}

	l := slog.New(handler).With(
		slog.String("svc", "wxdown-webserver"),
		slog.String("mode", serverMode),
	)

	mu.Lock()
	current = l
	mu.Unlock()

	slog.SetDefault(l)
	return closeFn, nil
}

func L() *slog.Logger {
	mu.RLock()
	l := current
	mu.RUnlock()
	if l != nil {
		return l
	}
	return slog.Default()
}

func WithKV(kv ...any) *slog.Logger {
	return L().With(kv...)
}

func Error(ctx context.Context, msg string, err error, kv ...any) {
	if err != nil {
		kv = append(kv, "err", err)
	}
	L().ErrorContext(ctx, msg, kv...)
}

func Wrap(err error, msg string) error {
	if err == nil {
		return nil
	}
	return errors.New(msg + ": " + err.Error())
}

func Now() time.Time { return time.Now() }

func parseLevel(s string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "debug":
		return slog.LevelDebug
	case "info", "":
		return slog.LevelInfo
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

