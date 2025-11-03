package display

import (
	"io"
	"log"
	"os"
)

// ConsoleAwareLogger is a logger that can suppress output when console display is active
type ConsoleAwareLogger struct {
	logger      Logger
	consoleMode bool
	originalOut *os.File
	nullWriter  io.Writer
}

// NewConsoleAwareLogger creates a logger that suppresses output during console display
func NewConsoleAwareLogger(baseLogger Logger) *ConsoleAwareLogger {
	return &ConsoleAwareLogger{
		logger:      baseLogger,
		consoleMode: false,
		originalOut: os.Stdout,
		nullWriter:  io.Discard,
	}
}

// SetConsoleMode enables or disables console display mode
func (l *ConsoleAwareLogger) SetConsoleMode(enabled bool) {
	l.consoleMode = enabled

	if enabled {
		// Redirect standard log output to prevent interference
		log.SetOutput(l.nullWriter)
	} else {
		// Restore normal log output
		log.SetOutput(l.originalOut)
	}
}

// IsConsoleMode returns true if console mode is active
func (l *ConsoleAwareLogger) IsConsoleMode() bool {
	return l.consoleMode
}

// Logger interface implementation - suppress output when console mode is active
func (l *ConsoleAwareLogger) Debug(msg string, args ...interface{}) {
	if !l.consoleMode && l.logger != nil {
		l.logger.Debug(msg, args...)
	}
}

func (l *ConsoleAwareLogger) Info(msg string, args ...interface{}) {
	if !l.consoleMode && l.logger != nil {
		l.logger.Info(msg, args...)
	}
}

func (l *ConsoleAwareLogger) Warn(msg string, args ...interface{}) {
	if !l.consoleMode && l.logger != nil {
		l.logger.Warn(msg, args...)
	}
}

func (l *ConsoleAwareLogger) Error(msg string, args ...interface{}) {
	if !l.consoleMode && l.logger != nil {
		l.logger.Error(msg, args...)
	}
}

// Emergency logging methods that always output (for critical errors)
func (l *ConsoleAwareLogger) CriticalError(msg string, args ...interface{}) {
	// Always output critical errors, even in console mode
	// But restore terminal first if in console mode
	if l.consoleMode {
		// Temporarily restore terminal
		_, _ = os.Stdout.WriteString("\033[?25h\033[0m") // Show cursor and reset
	}

	if l.logger != nil {
		l.logger.Error("CRITICAL: "+msg, args...)
	}
}
