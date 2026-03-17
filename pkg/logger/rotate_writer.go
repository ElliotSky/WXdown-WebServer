package logger

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type rotatingFileWriter struct {
	path string

	maxBytes   int64
	maxBackups int
	maxAgeDays int

	mu   sync.Mutex
	file *os.File
	size int64
}

func newRotatingFileWriter(path string, maxSizeMB int, maxBackups int, maxAgeDays int) (*rotatingFileWriter, error) {
	if strings.TrimSpace(path) == "" {
		return nil, fmt.Errorf("log file path is empty")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return nil, err
	}

	w := &rotatingFileWriter{
		path:       path,
		maxBytes:   int64(maxSizeMB) * 1024 * 1024,
		maxBackups: maxBackups,
		maxAgeDays: maxAgeDays,
	}
	if err := w.openExistingOrCreate(); err != nil {
		return nil, err
	}
	return w, nil
}

func (w *rotatingFileWriter) openExistingOrCreate() error {
	f, err := os.OpenFile(w.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	info, err := f.Stat()
	if err != nil {
		f.Close()
		return err
	}
	w.file = f
	w.size = info.Size()
	return nil
}

func (w *rotatingFileWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.file == nil {
		if err := w.openExistingOrCreate(); err != nil {
			return 0, err
		}
	}

	// maxBytes <= 0 表示不轮转
	if w.maxBytes > 0 && w.size+int64(len(p)) > w.maxBytes {
		if err := w.rotateLocked(); err != nil {
			// 轮转失败不应阻止写入：尝试继续写到原文件
		}
	}

	n, err := w.file.Write(p)
	w.size += int64(n)
	return n, err
}

func (w *rotatingFileWriter) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.file == nil {
		return nil
	}
	err := w.file.Close()
	w.file = nil
	w.size = 0
	return err
}

func (w *rotatingFileWriter) rotateLocked() error {
	if w.file != nil {
		_ = w.file.Close()
		w.file = nil
		w.size = 0
	}

	// app.log -> app.log.20260317-120000
	ts := time.Now().Format("20060102-150405")
	rotated := fmt.Sprintf("%s.%s", w.path, ts)
	if err := os.Rename(w.path, rotated); err != nil {
		// 如果原文件不存在，直接重开即可
		if !os.IsNotExist(err) {
			return err
		}
	}

	if err := w.openExistingOrCreate(); err != nil {
		return err
	}

	w.cleanupLocked()
	return nil
}

func (w *rotatingFileWriter) cleanupLocked() {
	dir := filepath.Dir(w.path)
	base := filepath.Base(w.path)

	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}

	type item struct {
		path string
		ts   time.Time
	}
	var files []item
	prefix := base + "."
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if !strings.HasPrefix(name, prefix) {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		files = append(files, item{path: filepath.Join(dir, name), ts: info.ModTime()})
	}

	if len(files) == 0 {
		return
	}

	sort.Slice(files, func(i, j int) bool { return files[i].ts.After(files[j].ts) })

	// 按天数清理
	if w.maxAgeDays > 0 {
		cutoff := time.Now().Add(-time.Duration(w.maxAgeDays) * 24 * time.Hour)
		for _, f := range files {
			if f.ts.Before(cutoff) {
				_ = os.Remove(f.path)
			}
		}
		// 重新过滤存在的文件（避免后续 maxBackups 误判）
		var kept []item
		for _, f := range files {
			if _, err := os.Stat(f.path); err == nil {
				kept = append(kept, f)
			}
		}
		files = kept
	}

	// 按数量清理（保留最新 N 个）
	if w.maxBackups > 0 && len(files) > w.maxBackups {
		for _, f := range files[w.maxBackups:] {
			_ = os.Remove(f.path)
		}
	}
}

var _ io.WriteCloser = (*rotatingFileWriter)(nil)

