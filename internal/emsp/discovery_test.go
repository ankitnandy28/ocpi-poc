package emsp

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestDiscoverVersionURL(t *testing.T) {
	var server *httptest.Server

	server = httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/ocpi/versions" {
				t.Errorf("unexpected path: %s", r.URL.Path)
			}

			if got := r.Header.Get("Authorization"); got != authorizationHeader("TOKEN_A") {
				t.Errorf("unexpected authorization header: %s", got)
			}

			w.Header().Set("Content-Type", "application/json")

			fmt.Fprintf(w, `{
				"status_code": 1000,
				"status_message": "Success",
				"data": [
					{"version": "2.2.1", "url": "%s/ocpi/2.2.1"},
					{"version": "2.3.0", "url": "%s/ocpi/2.3.0"}
				]
			}`, server.URL, server.URL)
		},
	))
	defer server.Close()

	client := NewClient(time.Second)

	got, err := client.DiscoverVersionURL(
		server.URL,
		"TOKEN_A",
		"2.3.0",
	)

	if err != nil {
		t.Fatalf("DiscoverVersionURL returned error: %v", err)
	}

	want := server.URL + "/ocpi/2.3.0"

	if got != want {
		t.Errorf("expected %s, got %s", want, got)
	}
}

func TestDiscoverVersionNotSupported(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			fmt.Fprint(w, `{
				"status_code": 1000,
				"data": [
					{
						"version": "2.2.1",
						"url": "http://localhost:8080/ocpi/2.2.1"
					}
				]
			}`)
		},
	))
	defer server.Close()

	client := NewClient(time.Second)

	_, err := client.DiscoverVersionURL(
		server.URL,
		"TOKEN_A",
		"2.3.0",
	)

	if err == nil {
		t.Fatal("expected unsupported version error")
	}

	if !strings.Contains(err.Error(), "2.3.0 is not supported") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestDiscoverVersionOCPIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")

			fmt.Fprint(w, `{
				"status_code": 2004,
				"status_message": "Unknown token",
				"data": []
			}`)
		},
	))
	defer server.Close()

	client := NewClient(time.Second)

	_, err := client.DiscoverVersionURL(
		server.URL,
		"TOKEN_A",
		"2.3.0",
	)

	if err == nil {
		t.Fatal("expected OCPI status error")
	}

	if !strings.Contains(err.Error(), "Unknown token") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestDiscoverEndpoints(t *testing.T) {
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/ocpi/2.3.0" {
				t.Errorf("unexpected path: %s", r.URL.Path)
			}

			w.Header().Set("Content-Type", "application/json")

			fmt.Fprintf(w, `{
				"status_code": 1000,
				"status_message": "Success",
				"data": {
					"endpoints": [
						{
							"identifier": "credentials",
							"url": "%s/ocpi/2.3.0/credentials"
						},
						{
							"identifier": "locations",
							"url": "%s/ocpi/2.3.0/locations"
						}
					]
				}
			}`, server.URL, server.URL)
		},
	))
	defer server.Close()

	client := NewClient(time.Second)

	endpoints, err := client.DiscoverEndpoints(
		server.URL+"/ocpi/2.3.0",
		"TOKEN_A",
	)

	if err != nil {
		t.Fatalf("DiscoverEndpoints returned error: %v", err)
	}

	if len(endpoints) != 2 {
		t.Fatalf("expected 2 endpoints, got %d", len(endpoints))
	}

	credentialsURL, err := FindEndpointURL(endpoints, "credentials")
	if err != nil {
		t.Fatalf("could not find credentials endpoint: %v", err)
	}

	if credentialsURL != server.URL+"/ocpi/2.3.0/credentials" {
		t.Errorf("unexpected credentials URL: %s", credentialsURL)
	}

	locationsURL, err := FindEndpointURL(endpoints, "locations")
	if err != nil {
		t.Fatalf("could not find locations endpoint: %v", err)
	}

	if locationsURL != server.URL+"/ocpi/2.3.0/locations" {
		t.Errorf("unexpected locations URL: %s", locationsURL)
	}
}

func TestFindEndpointURLMissing(t *testing.T) {
	_, err := FindEndpointURL(nil, "locations")

	if err == nil {
		t.Fatal("expected missing endpoint error")
	}
}
