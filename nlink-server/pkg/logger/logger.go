package logger

import (
	"fmt"
	"os"
	"strings"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var globalLogger *zap.Logger

// Init initializes the global logger with the given configuration.
// level: "debug", "info", "warn", "error"
// output: file path for log output, or "stdout"/"stderr"
func Init(level, output string, opts ...Option) error {
	cfg := &options{}
	for _, opt := range opts {
		opt(cfg)
	}

	// Parse log level
	zapLevel, err := parseLevel(level)
	if err != nil {
		return fmt.Errorf("invalid log level %q: %w", level, err)
	}

	// Build encoder config
	encoderCfg := zap.NewProductionEncoderConfig()
	encoderCfg.TimeKey = "ts"
	encoderCfg.EncodeTime = zapcore.ISO8601TimeEncoder
	encoderCfg.EncodeLevel = zapcore.CapitalLevelEncoder
	encoderCfg.EncodeDuration = zapcore.MillisDurationEncoder
	encoderCfg.EncodeCaller = zapcore.ShortCallerEncoder

	// Use console encoder for stdout/stderr, JSON for file output
	var encoder zapcore.Encoder
	if output == "" || output == "stdout" || output == "stderr" {
		encoderCfg.EncodeLevel = zapcore.CapitalColorLevelEncoder
		encoder = zapcore.NewConsoleEncoder(encoderCfg)
	} else {
		encoder = zapcore.NewJSONEncoder(encoderCfg)
	}

	// Determine output writer
	var writeSyncer zapcore.WriteSyncer
	switch {
	case output == "" || output == "stdout":
		writeSyncer = zapcore.AddSync(os.Stdout)
	case output == "stderr":
		writeSyncer = zapcore.AddSync(os.Stderr)
	default:
		// If rotation is configured, use the rotating writer
		if cfg.rotateConfig != nil {
			writeSyncer, err = newRotatingWriter(cfg.rotateConfig)
			if err != nil {
				return fmt.Errorf("failed to create rotating writer: %w", err)
			}
		} else {
			file, err := os.OpenFile(output, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
			if err != nil {
				return fmt.Errorf("failed to open log file %s: %w", output, err)
			}
			writeSyncer = zapcore.AddSync(file)
		}
	}

	core := zapcore.NewCore(encoder, writeSyncer, zapLevel)

	// Add caller and stacktrace for error+ levels
	zapOpts := []zap.Option{
		zap.AddCaller(),
		zap.AddStacktrace(zapcore.ErrorLevel),
	}

	if cfg.addCallerSkip > 0 {
		zapOpts = append(zapOpts, zap.AddCallerSkip(cfg.addCallerSkip))
	}

	globalLogger = zap.New(core, zapOpts...)

	return nil
}

// SetGlobal sets the global logger directly. Use this when the caller
// has already built a *zap.Logger (e.g. with a custom core) and wants
// logger.Get() to return it.
func SetGlobal(l *zap.Logger) {
	globalLogger = l
}

// Get returns the global logger. If Init has not been called, returns a nop logger.
func Get() *zap.Logger {
	if globalLogger == nil {
		return zap.NewNop()
	}
	return globalLogger
}

// Sync flushes any buffered log entries.
func Sync() error {
	if globalLogger != nil {
		return globalLogger.Sync()
	}
	return nil
}

// parseLevel converts a level string to a zapcore.Level.
func parseLevel(level string) (zapcore.Level, error) {
	switch strings.ToLower(level) {
	case "debug":
		return zapcore.DebugLevel, nil
	case "info":
		return zapcore.InfoLevel, nil
	case "warn", "warning":
		return zapcore.WarnLevel, nil
	case "error":
		return zapcore.ErrorLevel, nil
	case "fatal":
		return zapcore.FatalLevel, nil
	default:
		return zapcore.InfoLevel, fmt.Errorf("unknown level: %s", level)
	}
}

// options holds optional logger configuration.
type options struct {
	rotateConfig  *RotateConfig
	addCallerSkip int
}

// Option is a functional option for logger configuration.
type Option func(*options)

// WithRotation configures log file rotation.
func WithRotation(cfg *RotateConfig) Option {
	return func(o *options) {
		o.rotateConfig = cfg
	}
}

// WithCallerSkip adds additional caller skip frames.
func WithCallerSkip(skip int) Option {
	return func(o *options) {
		o.addCallerSkip = skip
	}
}

// NewNop creates a no-op logger for testing.
func NewNop() *zap.Logger {
	return zap.NewNop()
}
