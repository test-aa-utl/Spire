package logger

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

const (
	LevelDebug = slog.LevelDebug
	LevelInfo  = slog.LevelInfo
	LevelWarn  = slog.LevelWarn
	LevelError = slog.LevelError
)

// Config 日志配置
type Config struct {
	Level  string // debug / info / warn / error
	Dir    string // 日志目录（默认 "logs"）
	MaxAge int    // 保留天数（0 = 不过期）
	Name   string // 日志文件名前缀（默认 "server"）
}

var (
	logger *slog.Logger
	file   *os.File
	mu     sync.Mutex
	currentName string // 记录当前日志文件名前缀，用于 cleanOldLogs
)

// Init 初始化全局日志，应在启动时调用一次。
func Init(cfg Config) error {
	if cfg.Dir == "" {
		cfg.Dir = "logs"
	}
	if cfg.Name == "" {
		cfg.Name = "server"
	}
	currentName = cfg.Name

	level := parseLevel(cfg.Level)

	if err := os.MkdirAll(cfg.Dir, 0o755); err != nil {
		return fmt.Errorf("创建日志目录失败: %w", err)
	}

	// 每天一个日志文件
	name := fmt.Sprintf("%s-%s.log", cfg.Name, time.Now().Format("2006-01-02"))
	f, err := os.OpenFile(filepath.Join(cfg.Dir, name), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return fmt.Errorf("打开日志文件失败: %w", err)
	}
	file = f

	// 文件 handler：JSON 格式
	fileHandler := slog.NewJSONHandler(f, &slog.HandlerOptions{
		Level:     level,
		AddSource: true,
	})

	logger = slog.New(fileHandler)

	if cfg.MaxAge > 0 {
		cleanOldLogs(cfg.Dir, cfg.MaxAge)
	}

	return nil
}

// Debug 输出调试日志
func Debug(msg string, args ...any) { log(slog.LevelDebug, msg, args) }

// Info 输出信息日志
func Info(msg string, args ...any) { log(slog.LevelInfo, msg, args) }

// Warn 输出警告日志
func Warn(msg string, args ...any) { log(slog.LevelWarn, msg, args) }

// Error 输出错误日志
func Error(msg string, args ...any) { log(slog.LevelError, msg, args) }

func log(level slog.Level, msg string, args []any) {
	if logger == nil || !logger.Enabled(context.Background(), level) {
		return
	}
	var pcs [1]uintptr
	runtime.Callers(3, pcs[:])
	r := slog.NewRecord(time.Now(), level, msg, pcs[0])
	r.Add(args...)
	_ = logger.Handler().Handle(context.Background(), r)
}

// Close 关闭日志文件。
func Close() error {
	mu.Lock()
	defer mu.Unlock()
	if file != nil {
		return file.Close()
	}
	return nil
}

func parseLevel(s string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

func cleanOldLogs(dir string, maxAge int) {
	cutoff := time.Now().AddDate(0, 0, -maxAge)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	prefix := currentName + "-"
	for _, e := range entries {
		if e.IsDir() || !strings.HasPrefix(e.Name(), prefix) || !strings.HasSuffix(e.Name(), ".log") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		if info.ModTime().Before(cutoff) {
			_ = os.Remove(filepath.Join(dir, e.Name()))
		}
	}
}
