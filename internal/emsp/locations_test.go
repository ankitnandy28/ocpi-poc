package emsp

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestParseNextLink(t *testing.T) {
	tests := []struct {
		name string
		link string
		want string
	}{
		{
			name: "empty header",
			link: "",
			want: "",
		},
		{
			name: "next only",
			link: `<http://localhost:8080/locations?offset=10>; rel="next"`,
			want: "http://localhost:8080/locations?offset=10",
		},
		{
			name: "previous only",
			link: `<http://localhost:8080/locations?offset=0>; rel="prev"`,
			want: "",
		},
		{
			name: "next and previous",
			link: `<http://localhost:8080/x?offset=20>; rel="next", <http://localhost:8080/x?offset=0>; rel="prev"`,
			want: "http://localhost:8080/x?offset=20",
		},
		{
			name: "malformed header",
			link: `rel="next"`,
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseNextLink(tt.link)

			if got != tt.want {
				t.Errorf("expected %q, got %q", tt.want, got)
			}
		})
	}
}

func TestFetchLocationsMultiplePages(t *testing.T) {
	var server *httptest.Server
	requestCount := 0

	server = httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			requestCount++

			if got := r.Header.Get("Authorization"); got != authorizationHeader("TOKEN_C") {
				t.Errorf("unexpected Authorization header: %s", got)
			}

			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("X-Total-Count", "2")

			switch r.URL.Query().Get("offset") {
			case "":
				w.Header().Set(
					"Link",
					fmt.Sprintf(
						`<%s/ocpi/2.3.0/locations?offset=1&limit=1>; rel="next"`,
						server.URL,
					),
				)

				fmt.Fprint(w, `{
					"status_code": 1000,
					"status_message": "Success",
					"timestamp": "2026-12-23T00:00:00Z",
					"data": [
						{"id": "LOC01", "name": "Koramangala"}
					]
				}`)

			case "1":
				fmt.Fprint(w, `{
					"status_code": 1000,
					"status_message": "Success",
					"timestamp": "2026-12-23T01:00:00Z",
					"data": [
						{"id": "LOC02", "name": "Whitefield"}
					]
				}`)

			default:
				http.NotFound(w, r)
			}
		},
	))
	defer server.Close()

	client := NewClient(time.Second)

	result, err := client.FetchLocations(
		server.URL+"/ocpi/2.3.0/locations",
		"TOKEN_C",
	)

	if err != nil {
		t.Fatalf("FetchLocations returned error: %v", err)
	}

	if requestCount != 2 {
		t.Errorf("expected 2 requests, got %d", requestCount)
	}

	if len(result.Data) != 2 {
		t.Fatalf("expected 2 locations, got %d", len(result.Data))
	}

	if result.Data[0]["id"] != "LOC01" {
		t.Errorf("expected LOC01, got %v", result.Data[0]["id"])
	}

	if result.Data[1]["id"] != "LOC02" {
		t.Errorf("expected LOC02, got %v", result.Data[1]["id"])
	}

	if result.Timestamp != "2026-12-23T01:00:00Z" {
		t.Errorf("unexpected final timestamp: %s", result.Timestamp)
	}
}

func TestFetchLocationsHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)

			fmt.Fprint(w, `{
				"status_code": 2004,
				"status_message": "Unknown token",
				"data": []
			}`)
		},
	))
	defer server.Close()

	client := NewClient(time.Second)

	_, err := client.FetchLocations(
		server.URL+"/locations",
		"TOKEN_INVALID",
	)

	if err == nil {
		t.Fatal("expected HTTP error")
	}

	if !strings.Contains(err.Error(), "HTTP 401") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestFetchLocationsOCPIError(t *testing.T) {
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

	_, err := client.FetchLocations(
		server.URL+"/locations",
		"TOKEN_INVALID",
	)

	if err == nil {
		t.Fatal("expected OCPI error")
	}

	if !strings.Contains(err.Error(), "Unknown token") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestFetchLocationsRejectsPaginationCycle(t *testing.T) {
	var server *httptest.Server

	server = httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set(
				"Link",
				fmt.Sprintf(`<%s/locations>; rel="next"`, server.URL),
			)

			fmt.Fprint(w, `{
				"status_code": 1000,
				"status_message": "Success",
				"data": []
			}`)
		},
	))
	defer server.Close()

	client := NewClient(time.Second)

	_, err := client.FetchLocations(
		server.URL+"/locations",
		"TOKEN_C",
	)

	if err == nil {
		t.Fatal("expected pagination cycle error")
	}

	if !strings.Contains(err.Error(), "pagination cycle detected") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestFetchLocationsEmptyConfiguration(t *testing.T) {
	client := NewClient(time.Second)

	_, err := client.FetchLocations("", "TOKEN_C")

	if err == nil {
		t.Fatal("expected missing locations URL error")
	}

	_, err = client.FetchLocations("http://localhost/locations", "")

	if err == nil {
		t.Fatal("expected missing registered token error")
	}
}
