# API Contracts: {{FEATURE_NAME}}

**Date**: {{DATE}}
**Phase**: 1 - API Contract Design
**Status**: Draft

## Overview

This document defines the external API contracts for {{FEATURE_NAME}}. {{FEATURE_DESCRIPTION}}

## API Endpoints

### External API Integrations

```go
// {{SERVICE_NAME}}Client defines external API integration patterns
type {{SERVICE_NAME}}Client interface {
    // Primary API operations
    {{PRIMARY_OPERATION}}(ctx context.Context, request {{REQUEST_TYPE}}) ({{RESPONSE_TYPE}}, error)
    
    // Health check for external service availability
    HealthCheck(ctx context.Context) error
    
    // Cleanup and connection management
    Close() error
}
```

### HTTP Client Configuration

```go
// {{SERVICE_NAME}}Config defines configuration for external API clients
type {{SERVICE_NAME}}Config struct {
    BaseURL       string        `json:"base_url"`
    APIKey        string        `json:"api_key,omitempty"`
    Timeout       time.Duration `json:"timeout"`
    RetryAttempts int           `json:"retry_attempts"`
    UserAgent     string        `json:"user_agent"`
}
```

## Data Models

### Request/Response Models

```go
// {{REQUEST_TYPE}} defines the request structure for external API calls
type {{REQUEST_TYPE}} struct {
    // Add request fields based on feature requirements
    {{REQUEST_FIELDS}}
}

// {{RESPONSE_TYPE}} defines the response structure from external APIs
type {{RESPONSE_TYPE}} struct {
    // Add response fields based on feature requirements
    {{RESPONSE_FIELDS}}
}
```

## Error Handling

### Error Types

```go
// {{SERVICE_NAME}}Error represents errors specific to {{FEATURE_NAME}}
type {{SERVICE_NAME}}Error struct {
    Code        string                 `json:"code"`
    Message     string                 `json:"message"`
    Details     string                 `json:"details,omitempty"`
    Timestamp   time.Time              `json:"timestamp"`
    Source      string                 `json:"source"`
    Retryable   bool                   `json:"retryable"`
    Context     map[string]interface{} `json:"context,omitempty"`
    Suggestions []string               `json:"suggestions,omitempty"`
}

// Error codes for {{FEATURE_NAME}}
const (
    Err{{ERROR_CODE_1}} = "{{ERROR_CODE_1}}"
    Err{{ERROR_CODE_2}} = "{{ERROR_CODE_2}}"
    Err{{ERROR_CODE_3}} = "{{ERROR_CODE_3}}"
)
```

### Error Handling Patterns

```go
// Error creation helpers
func New{{SERVICE_NAME}}Error(code, message string, retryable bool) *{{SERVICE_NAME}}Error {
    return &{{SERVICE_NAME}}Error{
        Code:      code,
        Message:   message,
        Timestamp: time.Now(),
        Source:    "{{SERVICE_NAME}}",
        Retryable: retryable,
    }
}

// Error checking utilities
func Is{{ERROR_TYPE}}Error(err error) bool {
    var serviceErr *{{SERVICE_NAME}}Error
    return errors.As(err, &serviceErr) && serviceErr.Code == Err{{ERROR_TYPE}}
}
```

## Contract Versioning

### Version Management

- **Contract Documents**: Follow semantic versioning (MAJOR.MINOR.PATCH)
- **API Changes**: Version negotiation through Accept headers or version parameters
- **Schema Evolution**: Additive changes preferred, breaking changes require version bump
- **Compatibility Rules**: Maintain backward compatibility for at least 6 months

### Version Tracking

```go
// ContractVersion defines contract versioning information
type ContractVersion struct {
    Version     string    `json:"version"`
    CreatedAt   time.Time `json:"created_at"`
    Description string    `json:"description"`
    Breaking    bool      `json:"breaking"`
    Deprecated  bool      `json:"deprecated"`
}
```

## Testing Contracts

### Contract Testing Framework

```go
// {{SERVICE_NAME}}ContractTest defines contract testing interface
type {{SERVICE_NAME}}ContractTest interface {
    // Test external API contract compliance
    TestExternalAPIContract(client {{SERVICE_NAME}}Client) error
}
```
