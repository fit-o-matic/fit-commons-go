package httpc

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestNew(t *testing.T) {
	client := New()
	if client == nil {
		t.Fatal("expected non-nil client")
	}
	if client.httpClient.Timeout != 30*time.Second {
		t.Errorf("expected default timeout 30s, got %v", client.httpClient.Timeout)
	}
}

func TestWithTimeout(t *testing.T) {
	client := New(WithTimeout(5 * time.Second))
	if client.httpClient.Timeout != 5*time.Second {
		t.Errorf("expected timeout 5s, got %v", client.httpClient.Timeout)
	}
}

func TestWithBaseURL(t *testing.T) {
	client := New(WithBaseURL("https://example.com"))
	if client.baseURL != "https://example.com" {
		t.Errorf("expected baseURL https://example.com, got %s", client.baseURL)
	}
}

func TestWithHeader(t *testing.T) {
	client := New(WithHeader("X-Custom", "value"))
	if client.headers.Get("X-Custom") != "value" {
		t.Errorf("expected header X-Custom=value, got %s", client.headers.Get("X-Custom"))
	}
}

func TestWithCredentials(t *testing.T) {
	creds := StaticToken("test-token")
	client := New(WithCredentials(creds))
	if client.credentials == nil {
		t.Fatal("expected credentials to be set")
	}
}

func TestWithTransport(t *testing.T) {
	transport := &MockTransport{
		RoundTripFunc: func(req *http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader("{}"))}, nil
		},
	}
	client := New(WithTransport(transport))
	if client.httpClient.Transport != transport {
		t.Error("expected custom transport to be set")
	}
}

func TestGet(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/test" {
			t.Errorf("expected path /test, got %s", r.URL.Path)
		}
		json.NewEncoder(w).Encode(map[string]string{"key": "value"})
	}))
	defer server.Close()

	client := New(WithBaseURL(server.URL))
	var result map[string]string
	err := client.Get(context.Background(), "/test", &result)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result["key"] != "value" {
		t.Errorf("expected key=value, got %v", result)
	}
}

func TestPost(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("expected Content-Type application/json, got %s", r.Header.Get("Content-Type"))
		}

		var body map[string]string
		json.NewDecoder(r.Body).Decode(&body)
		if body["input"] != "data" {
			t.Errorf("expected body input=data, got %v", body)
		}

		json.NewEncoder(w).Encode(map[string]string{"output": "result"})
	}))
	defer server.Close()

	client := New(WithBaseURL(server.URL))
	var result map[string]string
	err := client.Post(context.Background(), "/test", map[string]string{"input": "data"}, &result)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result["output"] != "result" {
		t.Errorf("expected output=result, got %v", result)
	}
}

func TestPut(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			t.Errorf("expected PUT, got %s", r.Method)
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]bool{"updated": true})
	}))
	defer server.Close()

	client := New(WithBaseURL(server.URL))
	var result map[string]bool
	err := client.Put(context.Background(), "/resource", map[string]string{"name": "test"}, &result)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result["updated"] {
		t.Error("expected updated=true")
	}
}

func TestDelete(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("expected DELETE, got %s", r.Method)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	client := New(WithBaseURL(server.URL))
	err := client.Delete(context.Background(), "/resource")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCredentialsApplied(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if auth != "Bearer test-token" {
			t.Errorf("expected Bearer test-token, got %s", auth)
		}
		json.NewEncoder(w).Encode(map[string]string{})
	}))
	defer server.Close()

	client := New(
		WithBaseURL(server.URL),
		WithCredentials(StaticToken("test-token")),
	)
	var result map[string]string
	err := client.Get(context.Background(), "/secure", &result)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCredentialsError(t *testing.T) {
	client := New(
		WithBaseURL("http://localhost"),
		WithCredentials(MockCredentials{Err: errors.New("cred error")}),
	)
	var result map[string]string
	err := client.Get(context.Background(), "/test", &result)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "cred error") {
		t.Errorf("expected cred error, got %v", err)
	}
}

func TestHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error": "not found"}`))
	}))
	defer server.Close()

	client := New(WithBaseURL(server.URL))
	var result map[string]string
	err := client.Get(context.Background(), "/missing", &result)
	if err == nil {
		t.Fatal("expected error")
	}

	var httpErr *Error
	if !errors.As(err, &httpErr) {
		t.Fatalf("expected *Error, got %T", err)
	}
	if httpErr.StatusCode != 404 {
		t.Errorf("expected status 404, got %d", httpErr.StatusCode)
	}
	if !strings.Contains(string(httpErr.Body), "not found") {
		t.Errorf("expected body to contain 'not found', got %s", httpErr.Body)
	}
}

func TestDefaultHeaders(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Api-Key") != "secret" {
			t.Errorf("expected X-Api-Key=secret, got %s", r.Header.Get("X-Api-Key"))
		}
		json.NewEncoder(w).Encode(map[string]string{})
	}))
	defer server.Close()

	client := New(
		WithBaseURL(server.URL),
		WithHeader("X-Api-Key", "secret"),
	)
	var result map[string]string
	err := client.Get(context.Background(), "/test", &result)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestPrettyJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{
			"name":  "test",
			"items": []int{1, 2, 3},
		})
	}))
	defer server.Close()

	client := New(WithBaseURL(server.URL))
	var result PrettyJSON
	err := client.Get(context.Background(), "/test", &result)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := result.String()
	if !strings.Contains(output, "\"name\": \"test\"") {
		t.Errorf("expected pretty output with name, got %s", output)
	}
	if !strings.Contains(output, "\n") {
		t.Error("expected multi-line output")
	}
}

func TestPrettyJSONData(t *testing.T) {
	var p PrettyJSON
	json.Unmarshal([]byte(`{"key": "value"}`), &p)

	data := p.Data()
	if data == nil {
		t.Fatal("expected data to be set")
	}
	m, ok := data.(map[string]any)
	if !ok {
		t.Fatalf("expected map, got %T", data)
	}
	if m["key"] != "value" {
		t.Errorf("expected key=value, got %v", m["key"])
	}
}

func TestPrettyJSONEmpty(t *testing.T) {
	var p PrettyJSON
	if p.String() != "" {
		t.Errorf("expected empty string for nil data, got %s", p.String())
	}
}

func TestErrorString(t *testing.T) {
	err := &Error{StatusCode: 500, Body: []byte("internal error")}
	s := err.Error()
	if !strings.Contains(s, "500") {
		t.Errorf("expected '500' in error, got %s", s)
	}
	if !strings.Contains(s, "internal error") {
		t.Errorf("expected 'internal error' in error, got %s", s)
	}
}

func TestContextCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(100 * time.Millisecond)
		json.NewEncoder(w).Encode(map[string]string{})
	}))
	defer server.Close()

	client := New(WithBaseURL(server.URL))
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	var result map[string]string
	err := client.Get(ctx, "/test", &result)
	if err == nil {
		t.Fatal("expected error due to cancelled context")
	}
}

func TestNilResult(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := New(WithBaseURL(server.URL))
	err := client.Get(context.Background(), "/test", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestWithMockTransport(t *testing.T) {
	client := New(
		WithBaseURL("https://api.example.com"),
		WithTransport(&MockTransport{
			RoundTripFunc: func(req *http.Request) (*http.Response, error) {
				if req.URL.Host != "api.example.com" {
					t.Errorf("expected host api.example.com, got %s", req.URL.Host)
				}
				body := `{"mocked": true}`
				return &http.Response{
					StatusCode: 200,
					Body:       io.NopCloser(bytes.NewBufferString(body)),
					Header:     make(http.Header),
				}, nil
			},
		}),
	)

	var result map[string]bool
	err := client.Get(context.Background(), "/test", &result)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result["mocked"] {
		t.Error("expected mocked=true")
	}
}
