package logger

import (
	"fmt"
	"time"
)

// Level 日志级别
type Level int

const (
	DEBUG Level = iota
	INFO
	WARN
	ERROR
)

var currentLevel = INFO

// SetLevel 设置日志级别
func SetLevel(level Level) {
	currentLevel = level
}

func logf(level Level, format string, args ...interface{}) {
	if level < currentLevel {
		return
	}
	prefix := ""
	switch level {
	case DEBUG:
		prefix = "[DEBUG]"
	case INFO:
		prefix = "[INFO]"
	case WARN:
		prefix = "[WARN]"
	case ERROR:
		prefix = "[ERROR]"
	}
	msg := fmt.Sprintf(format, args...)
	fmt.Printf("%s %s %s\n", time.Now().Format("2006-01-02 15:04:05"), prefix, msg)
}

func Debugf(format string, args ...interface{}) { logf(DEBUG, format, args...) }
func Infof(format string, args ...interface{})  { logf(INFO, format, args...) }
func Warnf(format string, args ...interface{})  { logf(WARN, format, args...) }
func Errorf(format string, args ...interface{}) { logf(ERROR, format, args...) }
