// Package httpc provides utilities for creating HTTP clients.
package httpc

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Client is a configurable HTTP client.
type Client struct {
	httpClient  *http.Client
	baseURL     string
	headers     http.Header
	credentials CredentialsProvider
}

// CredentialsProvider supplies credentials for HTTP requests.
// Implementations can fetch tokens dynamically, refresh expired tokens,
// or provide static credentials.
type CredentialsProvider interface {
	// Credentials returns the authorization header value.
	// Called before each request, allowing for token refresh.
	Credentials(ctx context.Context) (string, error)
}

// Option configures a Client.
type Option func(*Client)

// New creates a new HTTP client with the given options.
func New(opts ...Option) *Client {
	c := &Client{
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		headers: make(http.Header),
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// WithTimeout sets the request timeout.
func WithTimeout(d time.Duration) Option {
	return func(c *Client) {
		c.httpClient.Timeout = d
	}
}

// WithBaseURL sets the base URL for all requests.
func WithBaseURL(url string) Option {
	return func(c *Client) {
		c.baseURL = url
	}
}

// WithHeader adds a default header to all requests.
func WithHeader(key, value string) Option {
	return func(c *Client) {
		c.headers.Set(key, value)
	}
}

// WithCredentials sets the credentials provider.
func WithCredentials(p CredentialsProvider) Option {
	return func(c *Client) {
		c.credentials = p
	}
}

// WithHTTPClient sets a custom http.Client.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) {
		c.httpClient = hc
	}
}

// WithTransport sets a custom http.RoundTripper for the client.
// Useful for testing with mock transports.
func WithTransport(rt http.RoundTripper) Option {
	return func(c *Client) {
		c.httpClient.Transport = rt
	}
}

// Get performs a GET request and decodes the JSON response into result.
func (c *Client) Get(ctx context.Context, path string, result any) error {
	return c.do(ctx, http.MethodGet, path, nil, result)
}

// Post performs a POST request with JSON body and decodes the response.
func (c *Client) Post(ctx context.Context, path string, body, result any) error {
	return c.do(ctx, http.MethodPost, path, body, result)
}

// Put performs a PUT request with JSON body and decodes the response.
func (c *Client) Put(ctx context.Context, path string, body, result any) error {
	return c.do(ctx, http.MethodPut, path, body, result)
}

// Delete performs a DELETE request.
func (c *Client) Delete(ctx context.Context, path string) error {
	return c.do(ctx, http.MethodDelete, path, nil, nil)
}

func (c *Client) do(ctx context.Context, method, path string, body, result any) error {
	url := c.baseURL + path

	var bodyReader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(data)
	}

	req, err := http.NewRequestWithContext(ctx, method, url, bodyReader)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	// Set default headers
	for key, values := range c.headers {
		for _, v := range values {
			req.Header.Add(key, v)
		}
	}

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	// Apply credentials if provider is set
	if c.credentials != nil {
		cred, err := c.credentials.Credentials(ctx)
		if err != nil {
			return fmt.Errorf("get credentials: %w", err)
		}
		if cred != "" {
			req.Header.Set("Authorization", cred)
		}
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return &Error{StatusCode: resp.StatusCode, Body: body}
	}

	if result != nil {
		if err := json.NewDecoder(resp.Body).Decode(result); err != nil && err != io.EOF {
			return fmt.Errorf("decode response: %w", err)
		}
	}

	return nil
}

// Error represents an HTTP error response.
type Error struct {
	StatusCode int
	Body       []byte
}

func (e *Error) Error() string {
	return fmt.Sprintf("http error %d: %s", e.StatusCode, string(e.Body))
}

// PrettyJSON captures any JSON response and provides pretty-printed output.
// Use this when you don't know or don't care about the exact response structure.
type PrettyJSON struct {
	data any
}

// String returns the pretty-printed JSON with 2-space indentation.
func (p *PrettyJSON) String() string {
	if p.data == nil {
		return ""
	}
	b, err := json.MarshalIndent(p.data, "", "  ")
	if err != nil {
		return fmt.Sprintf("marshal error: %v", err)
	}
	return string(b)
}

// Data returns the underlying parsed data.
func (p *PrettyJSON) Data() any {
	return p.data
}

// UnmarshalJSON implements json.Unmarshaler.
func (p *PrettyJSON) UnmarshalJSON(data []byte) error {
	return json.Unmarshal(data, &p.data)
}
