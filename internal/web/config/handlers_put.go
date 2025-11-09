package config

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
)

// UpdateConfig updates the configuration and persists it
func (s *Service) UpdateConfig(newConfig *ConfigurationSet, user string) (*ValidationResult, error) {
	// Validate configuration
	result := newConfig.Validate()
	s.audit.LogValidation(user, newConfig.Version, result.Valid, result.Errors)

	if !result.Valid {
		return result, fmt.Errorf("configuration validation failed: %d errors", len(result.Errors))
	}

	// Get changes for audit log
	changes := GetChanges(s.currentConfig, newConfig)

	// Update version and metadata
	oldVersion := s.currentConfig.Version
	newConfig.IncrementVersion(user)

	// Persist to disk
	if err := s.persistence.Save(newConfig, user); err != nil {
		s.audit.LogUpdate(user, "", oldVersion, newConfig.Version, changes, false, err)
		return nil, fmt.Errorf("failed to persist configuration: %w", err)
	}

	// Update current configuration
	s.currentConfig = newConfig

	// Log successful update
	s.audit.LogUpdate(user, "", oldVersion, newConfig.Version, changes, true, nil)
	s.log.Info("Configuration updated to version %d by %s (%d fields changed)",
		newConfig.Version, user, len(changes))

	return result, nil
}

// NewPutHandler creates an HTTP handler for PUT /api/config
func NewPutHandler(service *Service) http.HandlerFunc {
	var mu sync.Mutex // Prevent concurrent updates

	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// Lock to prevent concurrent updates
		mu.Lock()
		defer mu.Unlock()

		// TODO: Get user from session/auth context
		// For now, use placeholder values
		user := "admin" // Would come from auth middleware
		ipAddress := r.RemoteAddr

		// Read request body
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "Failed to read request body", http.StatusBadRequest)
			return
		}
		defer r.Body.Close()

		// Parse configuration
		var newConfig ConfigurationSet
		if err := json.Unmarshal(body, &newConfig); err != nil {
			http.Error(w, fmt.Sprintf("Invalid JSON: %v", err), http.StatusBadRequest)
			return
		}

		// Update configuration
		result, err := service.UpdateConfig(&newConfig, user)
		if err != nil {
			if result != nil && !result.Valid {
				// Validation errors - return 400 with details
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusBadRequest)
				json.NewEncoder(w).Encode(map[string]interface{}{
					"error":      "Configuration validation failed",
					"validation": result,
				})
				return
			}

			// Other errors - return 500
			http.Error(w, fmt.Sprintf("Failed to update configuration: %v", err),
				http.StatusInternalServerError)
			return
		}

		service.log.Info("Configuration updated successfully by %s from %s", user, ipAddress)

		// Return updated configuration
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": true,
			"version": newConfig.Version,
			"message": "Configuration updated successfully",
			"config":  service.GetConfig(RedactNone),
		})
	}
}
