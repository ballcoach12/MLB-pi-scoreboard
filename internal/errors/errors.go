package errors

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// ServiceError represents a standardized service error
type ServiceError struct {
	Code      string                 `json:"code"`
	Message   string                 `json:"message"`
	Details   string                 `json:"details,omitempty"`
	Timestamp time.Time              `json:"timestamp"`
	Source    string                 `json:"source"`
	Retryable bool                   `json:"retryable"`
	Context   map[string]interface{} `json:"context,omitempty"`
	cause     error                  // wrapped error
}

// Error implements the error interface
func (e *ServiceError) Error() string {
	if e.Details != "" {
		return fmt.Sprintf("%s: %s (%s)", e.Code, e.Message, e.Details)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// Unwrap returns the wrapped error for error unwrapping
func (e *ServiceError) Unwrap() error {
	return e.cause
}

// Is checks if the error matches the target error
func (e *ServiceError) Is(target error) bool {
	var se *ServiceError
	if errors.As(target, &se) {
		return e.Code == se.Code
	}
	return false
}

// NewServiceError creates a new service error
func NewServiceError(code, message, source string) *ServiceError {
	return &ServiceError{
		Code:      code,
		Message:   message,
		Timestamp: time.Now().UTC(),
		Source:    source,
		Retryable: false,
		Context:   make(map[string]interface{}),
	}
}

// NewRetryableError creates a new retryable service error
func NewRetryableError(code, message, source string) *ServiceError {
	err := NewServiceError(code, message, source)
	err.Retryable = true
	return err
}

// WrapError wraps an existing error as a service error
func WrapError(err error, code, message, source string) *ServiceError {
	return &ServiceError{
		Code:      code,
		Message:   message,
		Details:   err.Error(),
		Timestamp: time.Now().UTC(),
		Source:    source,
		Retryable: false,
		Context:   make(map[string]interface{}),
		cause:     err,
	}
}

// WrapRetryableError wraps an existing error as a retryable service error
func WrapRetryableError(err error, code, message, source string) *ServiceError {
	serviceErr := WrapError(err, code, message, source)
	serviceErr.Retryable = true
	return serviceErr
}

// WithDetails adds details to the error
func (e *ServiceError) WithDetails(details string) *ServiceError {
	e.Details = details
	return e
}

// WithContext adds context to the error
func (e *ServiceError) WithContext(key string, value interface{}) *ServiceError {
	if e.Context == nil {
		e.Context = make(map[string]interface{})
	}
	e.Context[key] = value
	return e
}

// WithContextMap adds multiple context values to the error
func (e *ServiceError) WithContextMap(ctx map[string]interface{}) *ServiceError {
	if e.Context == nil {
		e.Context = make(map[string]interface{})
	}
	for k, v := range ctx {
		e.Context[k] = v
	}
	return e
}

// IsRetryable checks if the error is retryable
func (e *ServiceError) IsRetryable() bool {
	return e.Retryable
}

// GetCode returns the error code
func (e *ServiceError) GetCode() string {
	return e.Code
}

// GetSource returns the error source
func (e *ServiceError) GetSource() string {
	return e.Source
}

// Common error constructors for frequently used errors

// MLBAPIError creates an MLB API related error
func MLBAPIError(message string, retryable bool) *ServiceError {
	err := NewServiceError(ErrMLBAPIUnavailable, message, "mlb-api")
	err.Retryable = retryable
	return err
}

// WeatherAPIError creates a weather API related error
func WeatherAPIError(message string, retryable bool) *ServiceError {
	err := NewServiceError(ErrWeatherAPIFailed, message, "weather-api")
	err.Retryable = retryable
	return err
}

// ConfigError creates a configuration related error
func ConfigError(code, message string) *ServiceError {
	return NewServiceError(code, message, "config")
}

// DisplayError creates a display related error
func DisplayError(code, message string) *ServiceError {
	return NewServiceError(code, message, "display")
}

// NetworkError creates a network related error
func NetworkError(message string, retryable bool) *ServiceError {
	err := NewServiceError(ErrNetworkUnavailable, message, "network")
	err.Retryable = retryable
	return err
}

// CacheError creates a cache related error
func CacheError(code, message string, retryable bool) *ServiceError {
	err := NewServiceError(code, message, "cache")
	err.Retryable = retryable
	return err
}

// Error checking utilities

// IsServiceError checks if an error is a ServiceError
func IsServiceError(err error) bool {
	var se *ServiceError
	return errors.As(err, &se)
}

// IsRetryableError checks if an error is retryable
func IsRetryableError(err error) bool {
	var se *ServiceError
	if errors.As(err, &se) {
		return se.IsRetryable()
	}
	return false
}

// GetErrorCode extracts the error code from a ServiceError
func GetErrorCode(err error) string {
	var se *ServiceError
	if errors.As(err, &se) {
		return se.GetCode()
	}
	return ""
}

// GetErrorSource extracts the error source from a ServiceError
func GetErrorSource(err error) string {
	var se *ServiceError
	if errors.As(err, &se) {
		return se.GetSource()
	}
	return ""
}

// HasErrorCode checks if an error has a specific error code
func HasErrorCode(err error, code string) bool {
	return GetErrorCode(err) == code
}

// Context utilities for error handling

type contextKey string

const (
	errorContextKey contextKey = "error_context"
)

// ErrorContext holds error-related context information
type ErrorContext struct {
	RequestID string                 `json:"request_id,omitempty"`
	UserID    string                 `json:"user_id,omitempty"`
	Operation string                 `json:"operation,omitempty"`
	Component string                 `json:"component,omitempty"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
}

// ContextWithErrorInfo adds error context to a context
func ContextWithErrorInfo(ctx context.Context, errorCtx *ErrorContext) context.Context {
	return context.WithValue(ctx, errorContextKey, errorCtx)
}

// ErrorContextFromContext extracts error context from a context
func ErrorContextFromContext(ctx context.Context) *ErrorContext {
	if errorCtx, ok := ctx.Value(errorContextKey).(*ErrorContext); ok {
		return errorCtx
	}
	return &ErrorContext{
		Metadata: make(map[string]interface{}),
	}
}

// EnrichError adds context information to a service error
func EnrichError(ctx context.Context, err *ServiceError) *ServiceError {
	errorCtx := ErrorContextFromContext(ctx)

	if errorCtx.RequestID != "" {
		err.WithContext("request_id", errorCtx.RequestID)
	}
	if errorCtx.UserID != "" {
		err.WithContext("user_id", errorCtx.UserID)
	}
	if errorCtx.Operation != "" {
		err.WithContext("operation", errorCtx.Operation)
	}
	if errorCtx.Component != "" && err.Source == "" {
		err.Source = errorCtx.Component
	}

	// Add metadata
	for k, v := range errorCtx.Metadata {
		err.WithContext(k, v)
	}

	return err
}
