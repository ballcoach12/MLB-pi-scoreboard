package mocks

import (
	"bytes"
	"io"
	"net/http"
	"sync"
)

// HTTPClient is a mock HTTP client for testing
type HTTPClient struct {
	mu        sync.Mutex
	responses map[string]*http.Response
	errors    map[string]error
	requests  []*http.Request
}

// NewHTTPClient creates a new mock HTTP client
func NewHTTPClient() *HTTPClient {
	return &HTTPClient{
		responses: make(map[string]*http.Response),
		errors:    make(map[string]error),
		requests:  make([]*http.Request, 0),
	}
}

// SetResponse sets a mock response for a specific URL
func (c *HTTPClient) SetResponse(url string, statusCode int, body string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.responses[url] = &http.Response{
		StatusCode: statusCode,
		Body:       io.NopCloser(bytes.NewBufferString(body)),
		Header:     make(http.Header),
	}
}

// SetError sets an error for a specific URL
func (c *HTTPClient) SetError(url string, err error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.errors[url] = err
}

// Do executes the mock HTTP request
func (c *HTTPClient) Do(req *http.Request) (*http.Response, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Record the request
	c.requests = append(c.requests, req)

	url := req.URL.String()

	// Check for error first
	if err, ok := c.errors[url]; ok {
		return nil, err
	}

	// Check for response
	if resp, ok := c.responses[url]; ok {
		return resp, nil
	}

	// Default 404 response
	return &http.Response{
		StatusCode: http.StatusNotFound,
		Body:       io.NopCloser(bytes.NewBufferString("")),
		Header:     make(http.Header),
	}, nil
}

// GetRequests returns all recorded requests
func (c *HTTPClient) GetRequests() []*http.Request {
	c.mu.Lock()
	defer c.mu.Unlock()

	reqs := make([]*http.Request, len(c.requests))
	copy(reqs, c.requests)
	return reqs
}

// GetRequestCount returns the number of requests made
func (c *HTTPClient) GetRequestCount() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.requests)
}

// Reset clears all recorded data
func (c *HTTPClient) Reset() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.responses = make(map[string]*http.Response)
	c.errors = make(map[string]error)
	c.requests = make([]*http.Request, 0)
}
