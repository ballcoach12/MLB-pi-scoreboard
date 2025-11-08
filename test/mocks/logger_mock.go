package mocks

import (
	"fmt"
	"sync"
)

// MockLogger implements the Logger interface for testing
type MockLogger struct {
	mu   sync.Mutex
	logs []LogEntry
}

// LogEntry represents a logged message
type LogEntry struct {
	Level   string
	Message string
	Args    []interface{}
}

// NewMockLogger creates a new mock logger
func NewMockLogger() *MockLogger {
	return &MockLogger{
		logs: make([]LogEntry, 0),
	}
}

// Info logs an info message
func (m *MockLogger) Info(msg string, args ...interface{}) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.logs = append(m.logs, LogEntry{
		Level:   "INFO",
		Message: msg,
		Args:    args,
	})
}

// Error logs an error message
func (m *MockLogger) Error(msg string, args ...interface{}) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.logs = append(m.logs, LogEntry{
		Level:   "ERROR",
		Message: msg,
		Args:    args,
	})
}

// Debug logs a debug message
func (m *MockLogger) Debug(msg string, args ...interface{}) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.logs = append(m.logs, LogEntry{
		Level:   "DEBUG",
		Message: msg,
		Args:    args,
	})
}

// Warn logs a warning message
func (m *MockLogger) Warn(msg string, args ...interface{}) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.logs = append(m.logs, LogEntry{
		Level:   "WARN",
		Message: msg,
		Args:    args,
	})
}

// GetLogs returns all logged messages
func (m *MockLogger) GetLogs() []LogEntry {
	m.mu.Lock()
	defer m.mu.Unlock()

	logs := make([]LogEntry, len(m.logs))
	copy(logs, m.logs)
	return logs
}

// GetLogsByLevel returns logs of a specific level
func (m *MockLogger) GetLogsByLevel(level string) []LogEntry {
	m.mu.Lock()
	defer m.mu.Unlock()

	var filtered []LogEntry
	for _, log := range m.logs {
		if log.Level == level {
			filtered = append(filtered, log)
		}
	}
	return filtered
}

// CountLogs returns the total number of logged messages
func (m *MockLogger) CountLogs() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.logs)
}

// CountLogsByLevel returns the number of logs for a specific level
func (m *MockLogger) CountLogsByLevel(level string) int {
	m.mu.Lock()
	defer m.mu.Unlock()

	count := 0
	for _, log := range m.logs {
		if log.Level == level {
			count++
		}
	}
	return count
}

// Clear clears all logged messages
func (m *MockLogger) Clear() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.logs = m.logs[:0]
}

// ContainsMessage checks if any log contains the given message
func (m *MockLogger) ContainsMessage(message string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()

	for _, log := range m.logs {
		formattedMsg := fmt.Sprintf(log.Message, log.Args...)
		if formattedMsg == message {
			return true
		}
	}
	return false
}

// LastLog returns the last logged message, or nil if none
func (m *MockLogger) LastLog() *LogEntry {
	m.mu.Lock()
	defer m.mu.Unlock()

	if len(m.logs) == 0 {
		return nil
	}
	return &m.logs[len(m.logs)-1]
}
