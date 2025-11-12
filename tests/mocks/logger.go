package mocks

import "fmt"

// MockLogger is a mock implementation of common Logger interface
type MockLogger struct {
	DebugCalls []string
	InfoCalls  []string
	WarnCalls  []string
	ErrorCalls []string
}

// NewMockLogger creates a new mock logger
func NewMockLogger() *MockLogger {
	return &MockLogger{
		DebugCalls: []string{},
		InfoCalls:  []string{},
		WarnCalls:  []string{},
		ErrorCalls: []string{},
	}
}

func (m *MockLogger) Debug(format string, args ...interface{}) {
	m.DebugCalls = append(m.DebugCalls, fmt.Sprintf(format, args...))
}

func (m *MockLogger) Info(format string, args ...interface{}) {
	m.InfoCalls = append(m.InfoCalls, fmt.Sprintf(format, args...))
}

func (m *MockLogger) Warn(format string, args ...interface{}) {
	m.WarnCalls = append(m.WarnCalls, fmt.Sprintf(format, args...))
}

func (m *MockLogger) Error(format string, args ...interface{}) {
	m.ErrorCalls = append(m.ErrorCalls, fmt.Sprintf(format, args...))
}

// Reset clears all recorded calls
func (m *MockLogger) Reset() {
	m.DebugCalls = []string{}
	m.InfoCalls = []string{}
	m.WarnCalls = []string{}
	m.ErrorCalls = []string{}
}

// CountCalls returns total number of calls across all levels
func (m *MockLogger) CountCalls() int {
	return len(m.DebugCalls) + len(m.InfoCalls) + len(m.WarnCalls) + len(m.ErrorCalls)
}
