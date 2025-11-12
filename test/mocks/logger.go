package mocks

import (
	"fmt"
	"sync"
)

// Logger is a mock logger for testing
type Logger struct {
	mu       sync.Mutex
	messages []LogMessage
	silent   bool
}

// LogMessage represents a logged message
type LogMessage struct {
	Level   string
	Message string
	Args    []interface{}
}

// NewLogger creates a new mock logger
func NewLogger() *Logger {
	return &Logger{
		messages: make([]LogMessage, 0),
		silent:   true, // Don't print during tests
	}
}

// NewVerboseLogger creates a logger that prints messages
func NewVerboseLogger() *Logger {
	return &Logger{
		messages: make([]LogMessage, 0),
		silent:   false,
	}
}

// Info logs an info message
func (l *Logger) Info(msg string, args ...interface{}) {
	l.log("INFO", msg, args...)
}

// Error logs an error message
func (l *Logger) Error(msg string, args ...interface{}) {
	l.log("ERROR", msg, args...)
}

// Debug logs a debug message
func (l *Logger) Debug(msg string, args ...interface{}) {
	l.log("DEBUG", msg, args...)
}

// Warn logs a warning message
func (l *Logger) Warn(msg string, args ...interface{}) {
	l.log("WARN", msg, args...)
}

func (l *Logger) log(level, msg string, args ...interface{}) {
	l.mu.Lock()
	defer l.mu.Unlock()

	message := LogMessage{
		Level:   level,
		Message: msg,
		Args:    args,
	}
	l.messages = append(l.messages, message)

	if !l.silent {
		formatted := fmt.Sprintf(msg, args...)
		fmt.Printf("[%s] %s\n", level, formatted)
	}
}

// GetMessages returns all logged messages
func (l *Logger) GetMessages() []LogMessage {
	l.mu.Lock()
	defer l.mu.Unlock()

	msgs := make([]LogMessage, len(l.messages))
	copy(msgs, l.messages)
	return msgs
}

// GetMessagesByLevel returns messages of a specific level
func (l *Logger) GetMessagesByLevel(level string) []LogMessage {
	l.mu.Lock()
	defer l.mu.Unlock()

	filtered := make([]LogMessage, 0)
	for _, msg := range l.messages {
		if msg.Level == level {
			filtered = append(filtered, msg)
		}
	}
	return filtered
}

// Reset clears all logged messages
func (l *Logger) Reset() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.messages = make([]LogMessage, 0)
}

// HasError checks if any error was logged
func (l *Logger) HasError() bool {
	return len(l.GetMessagesByLevel("ERROR")) > 0
}

// HasWarning checks if any warning was logged
func (l *Logger) HasWarning() bool {
	return len(l.GetMessagesByLevel("WARN")) > 0
}
