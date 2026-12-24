package emsp

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestAuthorizationHeader(t *testing.T) {
	got := authorizationHeader("TOKEN_A")
	want := "Token VE9LRU5fQQ=="

	if got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}

func TestGetJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet {
				t.Errorf("expected GET, got %s", r.Method)
			}

			if got := r.Header.Get("Authorization"); got != "Token VE9LRU5fQQ==" {
				t.Errorf("unexpected Authorization header: %s", got)
			}
			if r.Header.Get("X-Request-ID") == "" || r.Header.Get("X-Correlation-ID") == "" {
				t.Error("outbound OCPI GET is missing message-ID headers")
			}

			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"message":"success"}`)
		},
	))
	defer server.Close()

	client := NewClient(time.Second)

	var result struct {
		Message string `json:"message"`
	}

	err := client.GetJSON(server.URL, "TOKEN_A", &result)
	if err != nil {
		t.Fatalf("GetJSON returned error: %v", err)
	}

	if result.Message != "success" {
		t.Errorf("expected success, got %q", result.Message)
	}
}

func TestPostJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost {
				t.Errorf("expected POST, got %s", r.Method)
			}
			if got := r.Header.Get("Content-Type"); got != "application/json" {
				t.Errorf("unexpected Content-Type: %s", got)
			}
			if got := r.Header.Get("Authorization"); got != "Token VE9LRU5fQQ==" {
				t.Errorf("unexpected Authorization header: %s", got)
			}
			if r.Header.Get("X-Request-ID") == "" || r.Header.Get("X-Correlation-ID") == "" {
				t.Error("outbound OCPI POST is missing message-ID headers")
			}
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"status_code":1000}`)
		},
	))
	defer server.Close()
	client := NewClient(time.Second)
	body := map[string]string{
		"name": "Mock eMSP",
	}
	var result struct {
		StatusCode int `json:"status_code"`
	}
	err := client.PostJSON(server.URL, "TOKEN_A", body, &result)
	if err != nil {
		t.Fatalf("PostJSON returned error: %v", err)
	}
	if result.StatusCode != 1000 {
		t.Errorf("expected status 1000, got %d", result.StatusCode)
	}
}

func TestPostJSONAllowsAlreadyRegisteredResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusMethodNotAllowed)
			fmt.Fprint(w, `{"status_code":2001}`)
		},
	))
	defer server.Close()
	client := NewClient(time.Second)
	var result struct {
		StatusCode int `json:"status_code"`
	}
	err := client.PostJSON(
		server.URL,
		"TOKEN_A",
		map[string]string{"name": "Mock eMSP"},
		&result,
	)
	if err != nil {
		t.Fatalf("expected valid JSON to be decoded, got error: %v", err)
	}
	if result.StatusCode != 2001 {
		t.Errorf("expected OCPI status 2001, got %d", result.StatusCode)
	}
}

func TestGetJSONNonJSONNotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			http.NotFound(w, r)
		},
	))
	defer server.Close()
	client := NewClient(time.Second)
	var result map[string]any
	err := client.GetJSON(server.URL, "TOKEN_A", &result)

	if err == nil {
		t.Fatal("expected an error for non-JSON HTTP 404")
	}
	if !strings.Contains(err.Error(), "is the route registered?") {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestNewClientDefaultTimeout(t *testing.T) {
	client := NewClient(0)
	if client.httpClient.Timeout != defaultHTTPTimeout {
		t.Errorf(
			"expected default timeout %v, got %v",
			defaultHTTPTimeout,
			client.httpClient.Timeout,
		)
	}
}
