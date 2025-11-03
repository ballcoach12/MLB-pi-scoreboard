package retry

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

// Integration provides helper functions for integrating retry logic with existing services
type Integration struct {
	engine *Engine
	logger Logger
}

// NewIntegration creates a new retry integration helper
func NewIntegration(engine *Engine, logger Logger) *Integration {
	return &Integration{
		engine: engine,
		logger: logger,
	}
}

// HTTPClientWithRetry wraps an HTTP client with retry logic
func (i *Integration) HTTPClientWithRetry(serviceName string, client *http.Client, policy *Policy) *RetryHTTPClient {
	var retryPolicy Policy
	if policy != nil {
		retryPolicy = *policy
	} else {
		retryPolicy = i.engine.GetPolicy(serviceName)
	}

	return &RetryHTTPClient{
		client:      client,
		engine:      i.engine,
		serviceName: serviceName,
		policy:      retryPolicy,
		logger:      i.logger,
	}
}

// RetryHTTPClient wraps http.Client with retry capabilities
type RetryHTTPClient struct {
	client      *http.Client
	engine      *Engine
	serviceName string
	policy      Policy
	logger      Logger
}

// Get performs a GET request with retry logic
func (rhc *RetryHTTPClient) Get(ctx context.Context, url string) (*http.Response, error) {
	return rhc.Do(ctx, &http.Request{
		Method: http.MethodGet,
		URL:    mustParseURL(url),
	})
}

// Post performs a POST request with retry logic
func (rhc *RetryHTTPClient) Post(ctx context.Context, url, contentType string, body interface{}) (*http.Response, error) {
	req := &http.Request{
		Method: http.MethodPost,
		URL:    mustParseURL(url),
		Header: make(http.Header),
	}

	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	return rhc.Do(ctx, req)
}

// Do executes an HTTP request with retry logic
func (rhc *RetryHTTPClient) Do(ctx context.Context, req *http.Request) (*http.Response, error) {
	var lastResponse *http.Response

	operation := func(ctx context.Context) error {
		// Create a new request for each attempt (in case request body needs to be read again)
		reqCopy := req.Clone(ctx)

		resp, err := rhc.client.Do(reqCopy)
		if err != nil {
			if isRetryableHTTPError(err) {
				return NewRetryableError(err, true)
			}
			return NewRetryableError(err, false)
		}

		lastResponse = resp

		// Check if status code indicates a retryable error
		if resp.StatusCode >= 500 {
			resp.Body.Close() // Close body since we'll retry
			return NewRetryableErrorWithDelay(
				fmt.Errorf("server error: %d %s", resp.StatusCode, resp.Status),
				true,
				getRetryAfterFromHeader(resp),
			)
		}

		if resp.StatusCode == http.StatusTooManyRequests {
			resp.Body.Close() // Close body since we'll retry
			return NewRetryableErrorWithDelay(
				fmt.Errorf("rate limited: %d %s", resp.StatusCode, resp.Status),
				true,
				getRetryAfterFromHeader(resp),
			)
		}

		return nil
	}

	result := rhc.engine.ExecuteWithPolicy(ctx, rhc.serviceName, operation, rhc.policy)

	if !result.Success {
		return nil, result.LastError
	}

	return lastResponse, nil
}

// DatabaseIntegration provides retry helpers for database operations
type DatabaseIntegration struct {
	engine *Engine
	logger Logger
}

// NewDatabaseIntegration creates a database retry integration
func NewDatabaseIntegration(engine *Engine, logger Logger) *DatabaseIntegration {
	return &DatabaseIntegration{
		engine: engine,
		logger: logger,
	}
}

// ExecuteQuery executes a database query with retry logic
func (di *DatabaseIntegration) ExecuteQuery(ctx context.Context, serviceName string, queryFunc func(context.Context) error) error {
	result := di.engine.Execute(ctx, serviceName, queryFunc)

	if !result.Success {
		di.logger.Error("Database query failed after %d attempts: %v", result.Attempts, result.LastError)
		return result.LastError
	}

	di.logger.Debug("Database query succeeded after %d attempts in %v", result.Attempts, result.TotalTime)
	return nil
}

// ExecuteTransaction executes a database transaction with retry logic
func (di *DatabaseIntegration) ExecuteTransaction(ctx context.Context, serviceName string, txFunc func(context.Context) error) error {
	// Use conservative policy for transactions to avoid duplicate operations
	policy := ConservativePolicy()
	policy.MaxAttempts = 2 // Very conservative for transactions

	result := di.engine.ExecuteWithPolicy(ctx, serviceName, txFunc, policy)

	if !result.Success {
		di.logger.Error("Database transaction failed after %d attempts: %v", result.Attempts, result.LastError)
		return result.LastError
	}

	di.logger.Debug("Database transaction succeeded after %d attempts in %v", result.Attempts, result.TotalTime)
	return nil
}

// FileOperationIntegration provides retry helpers for file operations
type FileOperationIntegration struct {
	engine *Engine
	logger Logger
}

// NewFileOperationIntegration creates a file operation retry integration
func NewFileOperationIntegration(engine *Engine, logger Logger) *FileOperationIntegration {
	return &FileOperationIntegration{
		engine: engine,
		logger: logger,
	}
}

// ReadFile reads a file with retry logic
func (foi *FileOperationIntegration) ReadFile(ctx context.Context, readFunc func(context.Context) ([]byte, error)) ([]byte, error) {
	var result []byte

	operation := func(ctx context.Context) (interface{}, error) {
		data, err := readFunc(ctx)
		if err != nil {
			return nil, err
		}
		return data, nil
	}

	value, retryResult := foi.engine.ExecuteWithResult(ctx, "filesystem", operation)

	if !retryResult.Success {
		foi.logger.Error("File read failed after %d attempts: %v", retryResult.Attempts, retryResult.LastError)
		return nil, retryResult.LastError
	}

	if data, ok := value.([]byte); ok {
		result = data
	}

	return result, nil
}

// WriteFile writes a file with retry logic
func (foi *FileOperationIntegration) WriteFile(ctx context.Context, writeFunc func(context.Context) error) error {
	result := foi.engine.Execute(ctx, "filesystem", writeFunc)

	if !result.Success {
		foi.logger.Error("File write failed after %d attempts: %v", result.Attempts, result.LastError)
		return result.LastError
	}

	return nil
}

// MLBAPIIntegration provides retry helpers specifically for MLB API operations
type MLBAPIIntegration struct {
	httpClient *RetryHTTPClient
	engine     *Engine
	logger     Logger
}

// NewMLBAPIIntegration creates MLB API retry integration
func NewMLBAPIIntegration(engine *Engine, logger Logger, httpClient *http.Client) *MLBAPIIntegration {
	integration := NewIntegration(engine, logger)

	// Register MLB API specific policy if not already registered
	apiPolicy := APIPolicy()
	apiPolicy.MaxAttempts = 5 // MLB API can be flaky, allow more retries
	apiPolicy.BackoffStrategy = ExponentialBackoff(3*time.Second, 2*time.Minute, 1.5)

	engine.RegisterPolicy("mlb-api", apiPolicy)

	retryClient := integration.HTTPClientWithRetry("mlb-api", httpClient, &apiPolicy)

	return &MLBAPIIntegration{
		httpClient: retryClient,
		engine:     engine,
		logger:     logger,
	}
}

// FetchGameData fetches MLB game data with retry logic
func (mai *MLBAPIIntegration) FetchGameData(ctx context.Context, url string) (*http.Response, error) {
	mai.logger.Debug("Fetching MLB game data: %s", url)

	resp, err := mai.httpClient.Get(ctx, url)
	if err != nil {
		mai.logger.Error("Failed to fetch MLB game data: %v", err)
		return nil, err
	}

	mai.logger.Debug("Successfully fetched MLB game data")
	return resp, nil
}

// FetchSchedule fetches MLB schedule with retry logic
func (mai *MLBAPIIntegration) FetchSchedule(ctx context.Context, url string) (*http.Response, error) {
	mai.logger.Debug("Fetching MLB schedule: %s", url)

	resp, err := mai.httpClient.Get(ctx, url)
	if err != nil {
		mai.logger.Error("Failed to fetch MLB schedule: %v", err)
		return nil, err
	}

	mai.logger.Debug("Successfully fetched MLB schedule")
	return resp, nil
}

// Utility functions

// mustParseURL parses a URL and panics on error (for internal use)
func mustParseURL(urlStr string) *url.URL {
	u, err := url.Parse(urlStr)
	if err != nil {
		panic(fmt.Sprintf("invalid URL: %s", urlStr))
	}
	return u
}

// isRetryableHTTPError determines if an HTTP error is retryable
func isRetryableHTTPError(err error) bool {
	if err == nil {
		return false
	}

	return IsNetworkError(err) || IsTimeoutError(err) || IsTemporaryError(err)
}

// getRetryAfterFromHeader extracts retry-after value from HTTP headers
func getRetryAfterFromHeader(resp *http.Response) time.Duration {
	retryAfter := resp.Header.Get("Retry-After")
	if retryAfter == "" {
		return 0
	}

	// Try to parse as seconds
	if seconds, err := time.ParseDuration(retryAfter + "s"); err == nil {
		return seconds
	}

	// Try to parse as HTTP date
	if t, err := time.Parse(time.RFC1123, retryAfter); err == nil {
		return time.Until(t)
	}

	return 0
}
