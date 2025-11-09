package config

import (
	"encoding/json"
	"net/http"

	"mlb-led-scoreboard/internal/logger"
)

// Service manages configuration operations
type Service struct {
	currentConfig *ConfigurationSet
	persistence   *PersistenceManager
	audit         *AuditLogger
	log           *logger.Logger
}

// NewService creates a new configuration service
func NewService(configPath string, log *logger.Logger) (*Service, error) {
	audit := NewAuditLogger(log)
	persistence := NewPersistenceManager(configPath, log, audit)

	// Load initial configuration
	config, err := persistence.Load()
	if err != nil {
		return nil, err
	}

	return &Service{
		currentConfig: config,
		persistence:   persistence,
		audit:         audit,
		log:           log.WithComponent("config-service"),
	}, nil
}

// GetConfig returns the current configuration (optionally redacted)
func (s *Service) GetConfig(redactLevel RedactionLevel) *ConfigurationSet {
	return s.currentConfig.Redact(redactLevel)
}

// NewGetHandler creates an HTTP handler for GET /api/config
func NewGetHandler(service *Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// TODO: Get user from session/auth context
		// For now, use placeholder values
		user := "admin" // Would come from auth middleware
		ipAddress := r.RemoteAddr

		// Determine redaction level based on user role
		// TODO: Get role from auth context
		redactLevel := RedactNone // Admin gets full access

		// Get configuration (redacted based on role)
		config := service.GetConfig(redactLevel)

		// Log access
		service.audit.LogRead(user, ipAddress, config.Version, redactLevel)

		// Return JSON response
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(config)
	}
}
