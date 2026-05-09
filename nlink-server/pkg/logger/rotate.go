package logger

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"go.uber.org/zap/zapcore"
)

// RotateConfig holds configuration for log file rotation.
type RotateConfig struct {
	// Filename is the path to the log file.
	Filename string
	// MaxSize is the maximum size in megabytes before rotation.
	MaxSize int
	// MaxBackups is the maximum number of old log files to retain.
	MaxBackups int
	// MaxAge is the maximum number of days to retain old log files.
	MaxAge int
	// Compress determines whether to gzip rotated log files.
	Compress bool
}

// rotatingWriter implements zapcore.WriteSyncer with log file rotation.
type rotatingWriter struct {
	cfg      *RotateConfig
	mu       sync.Mutex
	file     *os.File
	size     int64
	day      string // current day for daily rotation
}

// newRotatingWriter creates a new rotatingWriter.
func newRotatingWriter(cfg *RotateConfig) (zapcore.WriteSyncer, error) {
	if cfg.Filename == "" {
		return nil, fmt.Errorf("log filename is required")
	}
	if cfg.MaxSize <= 0 {
		cfg.MaxSize = 100 // default 100MB
	}
	if cfg.MaxBackups <= 0 {
		cfg.MaxBackups = 10
	}
	if cfg.MaxAge <= 0 {
		cfg.MaxAge = 30
	}

	// Ensure log directory exists
	dir := filepath.Dir(cfg.Filename)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create log directory %s: %w", dir, err)
	}

	w := &rotatingWriter{
		cfg: cfg,
		day: time.Now().Format("2006-01-02"),
	}

	if err := w.openFile(); err != nil {
		return nil, err
	}

	return w, nil
}

// Write implements io.Writer. It writes data to the log file and rotates if needed.
func (w *rotatingWriter) Write(p []byte) (n int, err error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	// Check if we need to rotate by size
	if w.size+int64(len(p)) > int64(w.cfg.MaxSize)*1024*1024 {
		if err := w.rotate(); err != nil {
			return 0, err
		}
	}

	// Check if we need to rotate by day
	currentDay := time.Now().Format("2006-01-02")
	if currentDay != w.day {
		if err := w.rotate(); err != nil {
			return 0, err
		}
		w.day = currentDay
	}

	n, err = w.file.Write(p)
	w.size += int64(n)
	return n, err
}

// Sync implements zapcore.WriteSyncer.
func (w *rotatingWriter) Sync() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.file != nil {
		return w.file.Sync()
	}
	return nil
}

// openFile opens or creates the log file.
func (w *rotatingWriter) openFile() error {
	f, err := os.OpenFile(w.cfg.Filename, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("failed to open log file: %w", err)
	}

	info, err := f.Stat()
	if err != nil {
		f.Close()
		return fmt.Errorf("failed to stat log file: %w", err)
	}

	w.file = f
	w.size = info.Size()
	return nil
}

// rotate closes the current file, renames it, and opens a new one.
func (w *rotatingWriter) rotate() error {
	if w.file != nil {
		w.file.Close()
	}

	// Generate rotated filename with timestamp
	timestamp := time.Now().Format("2006-01-02-15-04-05")
	ext := filepath.Ext(w.cfg.Filename)
	base := strings.TrimSuffix(w.cfg.Filename, ext)
	rotatedName := fmt.Sprintf("%s-%s%s", base, timestamp, ext)

	if err := os.Rename(w.cfg.Filename, rotatedName); err != nil {
		// If rename fails, try to open the existing file
		if openErr := w.openFile(); openErr != nil {
			return fmt.Errorf("failed to rotate and reopen: rotate=%v, open=%v", err, openErr)
		}
		return nil
	}

	// Open a new log file
	if err := w.openFile(); err != nil {
		return err
	}

	// Clean up old log files
	go w.cleanOldFiles()

	return nil
}

// cleanOldFiles removes log files that exceed MaxBackups or MaxAge.
func (w *rotatingWriter) cleanOldFiles() {
	dir := filepath.Dir(w.cfg.Filename)
	base := filepath.Base(w.cfg.Filename)
	ext := filepath.Ext(base)
	namePrefix := strings.TrimSuffix(base, ext)

	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}

	type logFile struct {
		name    string
		modTime time.Time
	}

	var files []logFile
	cutoff := time.Now().AddDate(0, 0, -w.cfg.MaxAge)

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasPrefix(name, namePrefix) || name == base {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			continue
		}

		// Remove files older than MaxAge
		if info.ModTime().Before(cutoff) {
			os.Remove(filepath.Join(dir, name))
			continue
		}

		files = append(files, logFile{name: name, modTime: info.ModTime()})
	}

	// Sort by modification time (newest first) and remove excess backups
	if len(files) > w.cfg.MaxBackups {
		sort.Slice(files, func(i, j int) bool {
			return files[i].modTime.After(files[j].modTime)
		})

		for _, f := range files[w.cfg.MaxBackups:] {
			os.Remove(filepath.Join(dir, f.name))
		}
	}
}
