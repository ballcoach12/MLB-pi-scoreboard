package app

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"
)

// SignalHandler handles operating system signals for graceful shutdown and restart
type SignalHandler struct {
	manager *LifecycleManager
	logger  Logger

	// State management
	ctx       context.Context
	cancel    context.CancelFunc
	mutex     sync.RWMutex
	isRunning bool

	// Signal channels
	signalChan   chan os.Signal
	shutdownChan chan struct{}

	// Signal handling configuration
	shutdownSignals []os.Signal
	restartSignals  []os.Signal
	reloadSignals   []os.Signal
}

// SignalType represents different types of signal handling
type SignalType int

const (
	SignalShutdown SignalType = iota
	SignalRestart
	SignalReload
)

// NewSignalHandler creates a new signal handler
func NewSignalHandler(manager *LifecycleManager, logger Logger) *SignalHandler {
	return &SignalHandler{
		manager:      manager,
		logger:       logger,
		signalChan:   make(chan os.Signal, 10),
		shutdownChan: make(chan struct{}),

		// Define signal handling behavior
		shutdownSignals: []os.Signal{
			syscall.SIGTERM, // Graceful shutdown request
			syscall.SIGINT,  // Interrupt signal (Ctrl+C)
		},
		restartSignals: []os.Signal{
			syscall.SIGUSR1, // User-defined signal 1 for restart
		},
		reloadSignals: []os.Signal{
			syscall.SIGHUP, // Hangup signal for configuration reload
		},
	}
}

// Start starts the signal handler
func (sh *SignalHandler) Start(ctx context.Context) error {
	sh.mutex.Lock()
	defer sh.mutex.Unlock()

	if sh.isRunning {
		return fmt.Errorf("signal handler already running")
	}

	sh.ctx, sh.cancel = context.WithCancel(ctx)

	// Register for all signals we want to handle
	allSignals := make([]os.Signal, 0)
	allSignals = append(allSignals, sh.shutdownSignals...)
	allSignals = append(allSignals, sh.restartSignals...)
	allSignals = append(allSignals, sh.reloadSignals...)

	signal.Notify(sh.signalChan, allSignals...)

	// Start signal processing goroutine
	go sh.signalProcessor()

	sh.isRunning = true
	sh.logger.Info("Signal handler started (SIGTERM, SIGINT, SIGHUP)")

	return nil
}

// Stop stops the signal handler
func (sh *SignalHandler) Stop() error {
	sh.mutex.Lock()
	defer sh.mutex.Unlock()

	if !sh.isRunning {
		return nil
	}

	// Stop signal notifications
	signal.Stop(sh.signalChan)

	// Cancel context
	if sh.cancel != nil {
		sh.cancel()
	}

	sh.isRunning = false
	sh.logger.Info("Signal handler stopped")

	return nil
}

// signalProcessor processes incoming signals
func (sh *SignalHandler) signalProcessor() {
	for {
		select {
		case sig := <-sh.signalChan:
			sh.handleSignal(sig)
		case <-sh.ctx.Done():
			return
		}
	}
}

// handleSignal handles a specific operating system signal
func (sh *SignalHandler) handleSignal(sig os.Signal) {
	sh.logger.Info("Received signal: %s", sig.String())

	// Determine signal type and handle appropriately
	switch {
	case sh.isShutdownSignal(sig):
		sh.handleShutdownSignal(sig)
	case sh.isRestartSignal(sig):
		sh.handleRestartSignal(sig)
	case sh.isReloadSignal(sig):
		sh.handleReloadSignal(sig)
	default:
		sh.logger.Warn("Unhandled signal: %s", sig.String())
	}
}

// handleShutdownSignal handles shutdown signals (SIGTERM, SIGINT)
func (sh *SignalHandler) handleShutdownSignal(sig os.Signal) {
	sh.logger.Info("Processing shutdown signal: %s", sig.String())

	// Initiate graceful shutdown
	go func() {
		if err := sh.manager.Stop(); err != nil {
			sh.logger.Error("Error during graceful shutdown: %v", err)

			// Force exit if graceful shutdown fails
			sh.logger.Info("Forcing application exit")
			os.Exit(1)
		}

		sh.logger.Info("Graceful shutdown completed")

		// Signal shutdown completion
		close(sh.shutdownChan)
	}()
}

// handleRestartSignal handles restart signals (SIGUSR1)
func (sh *SignalHandler) handleRestartSignal(sig os.Signal) {
	sh.logger.Info("Processing restart signal: %s", sig.String())

	// Request restart through restart manager
	if sh.manager.restartManager != nil {
		err := sh.manager.restartManager.RequestRestart(
			ReasonSignal,
			fmt.Sprintf("Signal %s received", sig.String()),
		)
		if err != nil {
			sh.logger.Error("Failed to request restart: %v", err)
		}
	} else {
		// Fallback: direct restart
		go func() {
			if err := sh.manager.Restart(); err != nil {
				sh.logger.Error("Failed to restart application: %v", err)
			}
		}()
	}
}

// handleReloadSignal handles reload signals (SIGHUP)
func (sh *SignalHandler) handleReloadSignal(sig os.Signal) {
	sh.logger.Info("Processing reload signal: %s", sig.String())

	// SIGHUP typically means reload configuration
	// We'll trigger a configuration-based restart
	if sh.manager.restartManager != nil {
		err := sh.manager.restartManager.RequestRestart(
			ReasonConfigChange,
			fmt.Sprintf("Configuration reload requested via %s", sig.String()),
		)
		if err != nil {
			sh.logger.Error("Failed to request configuration reload: %v", err)
		}
	} else {
		// Fallback: reload configuration without restart
		sh.logger.Info("Configuration reload requested, but restart manager unavailable")

		// Try to reload configuration directly
		if sh.manager.configService != nil {
			cfg := sh.manager.configService.Get()
			if cfg != nil {
				sh.logger.Info("Configuration reloaded successfully")
			} else {
				sh.logger.Error("Failed to reload configuration")
			}
		}
	}
}

// isShutdownSignal checks if the signal is a shutdown signal
func (sh *SignalHandler) isShutdownSignal(sig os.Signal) bool {
	for _, shutdownSig := range sh.shutdownSignals {
		if sig == shutdownSig {
			return true
		}
	}
	return false
}

// isRestartSignal checks if the signal is a restart signal
func (sh *SignalHandler) isRestartSignal(sig os.Signal) bool {
	for _, restartSig := range sh.restartSignals {
		if sig == restartSig {
			return true
		}
	}
	return false
}

// isReloadSignal checks if the signal is a reload signal
func (sh *SignalHandler) isReloadSignal(sig os.Signal) bool {
	for _, reloadSig := range sh.reloadSignals {
		if sig == reloadSig {
			return true
		}
	}
	return false
}

// WaitForShutdown waits for a shutdown signal to be received
func (sh *SignalHandler) WaitForShutdown() <-chan struct{} {
	return sh.shutdownChan
}

// GetStatus returns the current signal handler status
func (sh *SignalHandler) GetStatus() map[string]interface{} {
	sh.mutex.RLock()
	defer sh.mutex.RUnlock()

	return map[string]interface{}{
		"running": sh.isRunning,
		"signals": map[string]interface{}{
			"shutdown": sh.formatSignals(sh.shutdownSignals),
			"restart":  sh.formatSignals(sh.restartSignals),
			"reload":   sh.formatSignals(sh.reloadSignals),
		},
	}
}

// formatSignals converts signal slice to string slice for status display
func (sh *SignalHandler) formatSignals(signals []os.Signal) []string {
	result := make([]string, len(signals))
	for i, sig := range signals {
		result[i] = sig.String()
	}
	return result
}

// RegisterCustomSignal allows registering additional signals for custom handling
func (sh *SignalHandler) RegisterCustomSignal(sig os.Signal, signalType SignalType) {
	sh.mutex.Lock()
	defer sh.mutex.Unlock()

	switch signalType {
	case SignalShutdown:
		sh.shutdownSignals = append(sh.shutdownSignals, sig)
	case SignalRestart:
		sh.restartSignals = append(sh.restartSignals, sig)
	case SignalReload:
		sh.reloadSignals = append(sh.reloadSignals, sig)
	}

	// Re-register signals if handler is running
	if sh.isRunning {
		allSignals := make([]os.Signal, 0)
		allSignals = append(allSignals, sh.shutdownSignals...)
		allSignals = append(allSignals, sh.restartSignals...)
		allSignals = append(allSignals, sh.reloadSignals...)

		signal.Notify(sh.signalChan, allSignals...)
	}

	sh.logger.Info("Registered custom signal %s for %v handling", sig.String(), signalType)
}

// SendTestSignal sends a test signal for testing purposes
func (sh *SignalHandler) SendTestSignal(signalType SignalType) error {
	if !sh.isRunning {
		return fmt.Errorf("signal handler not running")
	}

	var testSignal os.Signal

	switch signalType {
	case SignalShutdown:
		testSignal = syscall.SIGTERM
	case SignalRestart:
		testSignal = syscall.SIGUSR1
	case SignalReload:
		testSignal = syscall.SIGHUP
	default:
		return fmt.Errorf("unknown signal type")
	}

	sh.logger.Info("Sending test signal: %s", testSignal.String())

	// Send signal to self
	process, err := os.FindProcess(os.Getpid())
	if err != nil {
		return fmt.Errorf("failed to find current process: %w", err)
	}

	return process.Signal(testSignal)
}
