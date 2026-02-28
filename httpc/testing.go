package httpc

import (
	"context"
	"net/http"
	"net/http/httptest"
)

// TestClient creates a client connected to a test server.
// Returns the client and a cleanup function that must be called when done.
//
// Usage:
//
//	client, cleanup := httpc.TestClient(func(w http.ResponseWriter, r *http.Request) {
//	    json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
//	})
//	defer cleanup()
//	// ... run tests with client
func TestClient(handler http.HandlerFunc, opts ...Option) (*Client, func()) {
	server := httptest.NewServer(handler)

	allOpts := append([]Option{WithBaseURL(server.URL)}, opts...)
	client := New(allOpts...)

	return client, server.Close
}

// MockTransport is a simple http.RoundTripper for testing.
type MockTransport struct {
	// RoundTripFunc is called for each request.
	RoundTripFunc func(*http.Request) (*http.Response, error)
}

// RoundTrip implements http.RoundTripper.
func (m *MockTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return m.RoundTripFunc(req)
}

// MockCredentials is a test credentials provider.
type MockCredentials struct {
	Token string
	Err   error
}

// Credentials implements CredentialsProvider.
func (m MockCredentials) Credentials(_ context.Context) (string, error) {
	if m.Err != nil {
		return "", m.Err
	}
	return m.Token, nil
}
