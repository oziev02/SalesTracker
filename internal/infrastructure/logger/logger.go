package logger

import (
	"io"
	"log"
	"os"
	"strings"
)

// Level represents logging level
type Level int

const (
	LevelDebug Level = iota
	LevelInfo
	LevelWarn
	LevelError
)

// Logger provides structured logging
type Logger struct {
	debug *log.Logger
	info  *log.Logger
	warn  *log.Logger
	error *log.Logger
	level Level
}

// NewLogger creates a new logger instance
func NewLogger(level string, output io.Writer) *Logger {
	if output == nil {
		output = os.Stdout
	}

	logLevel := parseLevel(level)

	return &Logger{
		debug: log.New(output, "[DEBUG] ", log.Ldate|log.Ltime|log.Lshortfile),
		info:  log.New(output, "[INFO]  ", log.Ldate|log.Ltime|log.Lshortfile),
		warn:  log.New(output, "[WARN]  ", log.Ldate|log.Ltime|log.Lshortfile),
		error: log.New(output, "[ERROR] ", log.Ldate|log.Ltime|log.Lshortfile),
		level: logLevel,
	}
}

// Debug logs a debug message
func (l *Logger) Debug(format string, v ...interface{}) {
	if l.level <= LevelDebug {
		l.debug.Printf(format, v...)
	}
}

// Info logs an info message
func (l *Logger) Info(format string, v ...interface{}) {
	if l.level <= LevelInfo {
		l.info.Printf(format, v...)
	}
}

// Warn logs a warning message
func (l *Logger) Warn(format string, v ...interface{}) {
	if l.level <= LevelWarn {
		l.warn.Printf(format, v...)
	}
}

// Error logs an error message
func (l *Logger) Error(format string, v ...interface{}) {
	if l.level <= LevelError {
		l.error.Printf(format, v...)
	}
}

// parseLevel parses log level from string
func parseLevel(level string) Level {
	switch strings.ToUpper(level) {
	case "DEBUG":
		return LevelDebug
	case "INFO":
		return LevelInfo
	case "WARN", "WARNING":
		return LevelWarn
	case "ERROR":
		return LevelError
	default:
		return LevelInfo
	}
}

