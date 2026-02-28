package httpc

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"
)

func TestTestClient(t *testing.T) {
	called := false
	client, cleanup := TestClient(func(w http.ResponseWriter, r *http.Request) {
		called = true
		if r.URL.Path != "/api/test" {
			t.Errorf("expected /api/test, got %s", r.URL.Path)
		}
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})
	defer cleanup()

	var result map[string]string
	err := client.Get(context.Background(), "/api/test", &result)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !called {
		t.Error("handler was not called")
	}
	if result["status"] != "ok" {
		t.Errorf("expected status=ok, got %v", result)
	}
}

func TestTestClientWithOptions(t *testing.T) {
	client, cleanup := TestClient(
		func(w http.ResponseWriter, r *http.Request) {
			auth := r.Header.Get("Authorization")
			if auth != "Bearer test-token" {
				t.Errorf("expected Bearer test-token, got %s", auth)
			}
			json.NewEncoder(w).Encode(map[string]string{})
		},
		WithCredentials(StaticToken("test-token")),
	)
	defer cleanup()

	var result map[string]string
	err := client.Get(context.Background(), "/test", &result)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestTestClientCleanup(t *testing.T) {
	client, cleanup := TestClient(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]string{})
	})

	// Should work before cleanup
	var result map[string]string
	err := client.Get(context.Background(), "/test", &result)
	if err != nil {
		t.Fatalf("unexpected error before cleanup: %v", err)
	}

	// Call cleanup
	cleanup()

	// Should fail after cleanup (server closed)
	err = client.Get(context.Background(), "/test", &result)
	if err == nil {
		t.Error("expected error after cleanup, server should be closed")
	}
}

func TestMockTransport(t *testing.T) {
	callCount := 0
	transport := &MockTransport{
		RoundTripFunc: func(req *http.Request) (*http.Response, error) {
			callCount++
			if req.Method != http.MethodGet {
				t.Errorf("expected GET, got %s", req.Method)
			}
			return nil, errors.New("mocked error")
		},
	}

	req, _ := http.NewRequest(http.MethodGet, "http://example.com", nil)
	_, err := transport.RoundTrip(req)

	if err == nil || err.Error() != "mocked error" {
		t.Errorf("expected 'mocked error', got %v", err)
	}
	if callCount != 1 {
		t.Errorf("expected 1 call, got %d", callCount)
	}
}

func TestMockCredentials(t *testing.T) {
	t.Run("with token", func(t *testing.T) {
		creds := MockCredentials{Token: "Bearer secret"}
		token, err := creds.Credentials(context.Background())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if token != "Bearer secret" {
			t.Errorf("expected 'Bearer secret', got %s", token)
		}
	})

	t.Run("with error", func(t *testing.T) {
		creds := MockCredentials{Err: errors.New("auth failed")}
		_, err := creds.Credentials(context.Background())
		if err == nil {
			t.Fatal("expected error")
		}
		if err.Error() != "auth failed" {
			t.Errorf("expected 'auth failed', got %v", err)
		}
	})

	t.Run("empty token", func(t *testing.T) {
		creds := MockCredentials{}
		token, err := creds.Credentials(context.Background())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if token != "" {
			t.Errorf("expected empty token, got %s", token)
		}
	})
}
