package config

import "strings"

// RedactionLevel defines the level of information redaction
type RedactionLevel int

const (
	// RedactNone shows all fields including sensitive data (admin role)
	RedactNone RedactionLevel = iota
	// RedactSensitive hides API keys and passwords (viewer role)
	RedactSensitive
	// RedactAll hides all configuration details (public/unauthenticated)
	RedactAll
)

const redactedPlaceholder = "***REDACTED***"

// Redact returns a redacted copy of the configuration based on the redaction level
func (cs *ConfigurationSet) Redact(level RedactionLevel) *ConfigurationSet {
	if level == RedactNone {
		return cs.Clone()
	}

	if level == RedactAll {
		// Return only metadata, no config details
		return &ConfigurationSet{
			ID:        cs.ID,
			Version:   cs.Version,
			UpdatedAt: cs.UpdatedAt,
			UpdatedBy: redactedPlaceholder,
			Config:    nil,
		}
	}

	// RedactSensitive: clone and redact sensitive fields
	redacted := cs.Clone()

	// Redact weather API key
	if redacted.Config.Weather.APIKey != "" {
		redacted.Config.Weather.APIKey = redactedPlaceholder
	}

	// Redact news source URLs (may contain API keys in query params)
	if len(redacted.Config.News.Sources) > 0 {
		redactedSources := make([]string, len(redacted.Config.News.Sources))
		for i, source := range redacted.Config.News.Sources {
			redactedSources[i] = redactURL(source)
		}
		redacted.Config.News.Sources = redactedSources
	}

	return redacted
}

// redactURL removes query parameters from URLs that may contain API keys
func redactURL(url string) string {
	if idx := strings.Index(url, "?"); idx != -1 {
		return url[:idx] + "?***REDACTED***"
	}
	return url
}

// IsSensitiveField checks if a field path is considered sensitive
func IsSensitiveField(fieldPath string) bool {
	sensitiveFields := []string{
		"weather.api_key",
		"news.sources",
	}

	for _, sensitive := range sensitiveFields {
		if fieldPath == sensitive {
			return true
		}
	}

	return false
}

// GetRedactionSummary returns a summary of what was redacted
func (cs *ConfigurationSet) GetRedactionSummary(level RedactionLevel) map[string]interface{} {
	summary := map[string]interface{}{
		"level": level,
	}

	switch level {
	case RedactNone:
		summary["redacted_fields"] = []string{}
		summary["description"] = "Full access - no redaction"
	case RedactSensitive:
		redactedFields := []string{}
		if cs.Config.Weather.APIKey != "" {
			redactedFields = append(redactedFields, "weather.api_key")
		}
		if len(cs.Config.News.Sources) > 0 {
			redactedFields = append(redactedFields, "news.sources")
		}
		summary["redacted_fields"] = redactedFields
		summary["description"] = "Viewer access - sensitive data redacted"
	case RedactAll:
		summary["redacted_fields"] = []string{"*"}
		summary["description"] = "Public access - all configuration hidden"
	}

	return summary
}
