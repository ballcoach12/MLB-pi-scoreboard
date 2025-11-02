package logger

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"
)

// Level represents logging levels
type Level int

const (
	LevelDebug Level = iota
	LevelInfo
	LevelWarn
	LevelError
)

// String returns the string representation of the log level
func (l Level) String() string {
	switch l {
	case LevelDebug:
		return "DEBUG"
	case LevelInfo:
		return "INFO"
	case LevelWarn:
		return "WARN"
	case LevelError:
		return "ERROR"
	default:
		return "UNKNOWN"
	}
}

// Entry represents a single log entry
type Entry struct {
	Timestamp time.Time              `json:"timestamp"`
	Level     string                 `json:"level"`
	Message   string                 `json:"message"`
	Context   map[string]interface{} `json:"context,omitempty"`
	Source    string                 `json:"source,omitempty"`
	Component string                 `json:"component,omitempty"`
}

// Logger provides structured logging functionality
type Logger struct {
	mu        sync.RWMutex
	level     Level
	output    io.Writer
	component string
	context   map[string]interface{}
	jsonMode  bool
}

// Config represents logger configuration
type Config struct {
	Level     string `json:"level"`
	JSONMode  bool   `json:"json_mode"`
	Component string `json:"component"`
}

// New creates a new logger instance
func New(config Config) *Logger {
	level := parseLevel(config.Level)

	return &Logger{
		level:     level,
		output:    os.Stdout,
		component: config.Component,
		context:   make(map[string]interface{}),
		jsonMode:  config.JSONMode,
	}
}

// NewDefault creates a logger with default settings
func NewDefault() *Logger {
	return &Logger{
		level:    LevelInfo,
		output:   os.Stdout,
		context:  make(map[string]interface{}),
		jsonMode: false,
	}
}

// WithComponent creates a new logger with the specified component name
func (l *Logger) WithComponent(component string) *Logger {
	l.mu.RLock()
	defer l.mu.RUnlock()

	newLogger := &Logger{
		level:     l.level,
		output:    l.output,
		component: component,
		context:   make(map[string]interface{}),
		jsonMode:  l.jsonMode,
	}

	// Copy existing context
	for k, v := range l.context {
		newLogger.context[k] = v
	}

	return newLogger
}

// WithContext creates a new logger with additional context
func (l *Logger) WithContext(ctx map[string]interface{}) *Logger {
	l.mu.RLock()
	defer l.mu.RUnlock()

	newLogger := &Logger{
		level:     l.level,
		output:    l.output,
		component: l.component,
		context:   make(map[string]interface{}),
		jsonMode:  l.jsonMode,
	}

	// Copy existing context
	for k, v := range l.context {
		newLogger.context[k] = v
	}

	// Add new context
	for k, v := range ctx {
		newLogger.context[k] = v
	}

	return newLogger
}

// WithField adds a field to the logger context
func (l *Logger) WithField(key string, value interface{}) *Logger {
	return l.WithContext(map[string]interface{}{key: value})
}

// SetLevel sets the minimum logging level
func (l *Logger) SetLevel(level Level) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.level = level
}

// SetOutput sets the output destination
func (l *Logger) SetOutput(output io.Writer) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.output = output
}

// Debug logs a debug message
func (l *Logger) Debug(msg string, args ...interface{}) {
	l.log(LevelDebug, msg, args...)
}

// Info logs an info message
func (l *Logger) Info(msg string, args ...interface{}) {
	l.log(LevelInfo, msg, args...)
}

// Warn logs a warning message
func (l *Logger) Warn(msg string, args ...interface{}) {
	l.log(LevelWarn, msg, args...)
}

// Error logs an error message
func (l *Logger) Error(msg string, args ...interface{}) {
	l.log(LevelError, msg, args...)
}

// log is the core logging function
func (l *Logger) log(level Level, msg string, args ...interface{}) {
	l.mu.RLock()
	// Quick level check without holding lock too long
	if level < l.level {
		l.mu.RUnlock()
		return
	}

	output := l.output
	jsonMode := l.jsonMode
	component := l.component

	// Copy context to avoid modifications during logging
	contextCopy := make(map[string]interface{})
	for k, v := range l.context {
		contextCopy[k] = v
	}
	l.mu.RUnlock()

	// Format message with arguments
	message := msg
	if len(args) > 0 {
		message = fmt.Sprintf(msg, args...)
	}

	// Get caller information
	source := l.getSource()

	entry := Entry{
		Timestamp: time.Now().UTC(),
		Level:     level.String(),
		Message:   message,
		Context:   contextCopy,
		Source:    source,
		Component: component,
	}

	if jsonMode {
		l.writeJSON(output, entry)
	} else {
		l.writeText(output, entry)
	}
}

// writeJSON writes log entry as JSON
func (l *Logger) writeJSON(output io.Writer, entry Entry) {
	data, err := json.Marshal(entry)
	if err != nil {
		// Fallback to basic logging if JSON marshalling fails
		fmt.Fprintf(output, "ERROR: Failed to marshal log entry: %v\n", err)
		return
	}

	fmt.Fprintf(output, "%s\n", data)
}

// writeText writes log entry as formatted text
func (l *Logger) writeText(output io.Writer, entry Entry) {
	timestamp := entry.Timestamp.Format("2006-01-02 15:04:05")

	// Basic format: timestamp [level] component: message
	line := fmt.Sprintf("%s [%s]", timestamp, entry.Level)

	if entry.Component != "" {
		line += fmt.Sprintf(" %s:", entry.Component)
	}

	line += fmt.Sprintf(" %s", entry.Message)

	// Add context if present
	if len(entry.Context) > 0 {
		contextParts := make([]string, 0, len(entry.Context))
		for k, v := range entry.Context {
			contextParts = append(contextParts, fmt.Sprintf("%s=%v", k, v))
		}
		line += fmt.Sprintf(" {%s}", strings.Join(contextParts, ", "))
	}

	// Add source in debug mode
	if entry.Source != "" && l.level <= LevelDebug {
		line += fmt.Sprintf(" [%s]", entry.Source)
	}

	fmt.Fprintf(output, "%s\n", line)
}

// getSource returns caller information for debugging
func (l *Logger) getSource() string {
	// Skip this function, the log function, and the public method
	_, file, line, ok := runtime.Caller(3)
	if !ok {
		return ""
	}

	// Get just the filename, not the full path
	parts := strings.Split(file, "/")
	filename := parts[len(parts)-1]

	return fmt.Sprintf("%s:%d", filename, line)
}

// parseLevel converts string level to Level type
func parseLevel(levelStr string) Level {
	switch strings.ToUpper(levelStr) {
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

// LogContext extracts logger from context
func LogContext(ctx context.Context) *Logger {
	if logger, ok := ctx.Value("logger").(*Logger); ok {
		return logger
	}
	return NewDefault()
}

// ContextWithLogger adds logger to context
func ContextWithLogger(ctx context.Context, logger *Logger) context.Context {
	return context.WithValue(ctx, "logger", logger)
}

// Standard logger instance for package-level functions
var std = NewDefault()

// SetStandardLogger sets the standard logger instance
func SetStandardLogger(logger *Logger) {
	std = logger
}

// Package-level convenience functions
func Debug(msg string, args ...interface{}) {
	std.Debug(msg, args...)
}

func Info(msg string, args ...interface{}) {
	std.Info(msg, args...)
}

func Warn(msg string, args ...interface{}) {
	std.Warn(msg, args...)
}

func Error(msg string, args ...interface{}) {
	std.Error(msg, args...)
}
