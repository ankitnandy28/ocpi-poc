package emsp

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"example.com/ocpi-poc/internal/models"
)

func newRegistrationTestServer(
	t *testing.T,
	alreadyRegistered bool,
) (*httptest.Server, *int, *int) {
	t.Helper()
	postCalls := 0
	putCalls := 0
	registeredToken := "TOKEN_C"
	if alreadyRegistered {
		registeredToken = "TOKEN_C_RENEWED"
	}
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch {
			case r.Method == http.MethodGet && r.URL.Path == "/ocpi/versions":
				fmt.Fprintf(w, `{
					"status_code": 1000,
					"status": "Success",
					"data": [{
						"version": "2.3.0",
						"url": "%s/ocpi/2.3.0"
					}]
				}`, server.URL)
			case r.Method == http.MethodGet && r.URL.Path == "/ocpi/2.3.0":
				fmt.Fprintf(w, `{
					"status_code": 1000,
					"status": "Success",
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
			case r.Method == http.MethodGet && r.URL.Path == "/ocpi/2.3.0/credentials":
				fmt.Fprint(w, `{
					"status": "Success",
					"status_code": 1000,
					"data": {
						"token": "TOKEN_CPO",
						"url": "http://localhost:8081",
						"roles": []
					}
				}`)
			case r.Method == http.MethodPost && r.URL.Path == "/ocpi/2.3.0/credentials":
				postCalls++

				var request models.OCPICredentialsRequest

				if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
					t.Errorf("could not decode POST request: %v", err)
					http.Error(w, "invalid request", http.StatusBadRequest)
					return
				}
				if request.Token != "TOKEN_B" {
					t.Errorf("expected TOKEN_B, got %s", request.Token)
				}

				if request.URL != "http://localhost:8083/ocpi/versions" {
					t.Errorf(
						"expected eMSP Versions URL http://localhost:8083/ocpi/versions, got %s",
						request.URL,
					)
				}

				if len(request.Roles) != 1 {
					t.Errorf(
						"expected exactly one role, got %d",
						len(request.Roles),
					)
				} else {
					role := request.Roles[0]

					if role.Role != "EMSP" {
						t.Errorf(
							"expected role EMSP, got %s",
							role.Role,
						)
					}

					if role.BusinessDetails.Name != "Mock eMSP (demo)" {
						t.Errorf(
							"expected business name 'Mock eMSP (demo)', got %s",
							role.BusinessDetails.Name,
						)
					}

					if role.CountryCode != "IN" {
						t.Errorf(
							"expected country code IN, got %s",
							role.CountryCode,
						)
					}

					if role.PartyID != "MSP" {
						t.Errorf(
							"expected party ID MSP, got %s",
							role.PartyID,
						)
					}
				}
				if alreadyRegistered {
					w.WriteHeader(http.StatusMethodNotAllowed)
					fmt.Fprint(w, `{
						"status": "Already registered",
						"status_code": 2001,
						"data": {}
					}`)
					return
				}

				fmt.Fprint(w, `{
					"status": "Success",
					"status_code": 1000,
					"data": {
						"token": "TOKEN_C"
					}
				}`)
			case r.Method == http.MethodPut && r.URL.Path == "/ocpi/2.3.0/credentials":
				putCalls++

				fmt.Fprint(w, `{
					"status": "Success",
					"status_code": 1000,
					"data": {
						"token": "TOKEN_C_RENEWED"
					}
				}`)

			case r.Method == http.MethodGet && r.URL.Path == "/ocpi/2.3.0/locations":
				expectedAuthorization := authorizationHeader(registeredToken)

				if got := r.Header.Get("Authorization"); got != expectedAuthorization {
					t.Errorf(
						"expected Authorization %q, got %q",
						expectedAuthorization,
						got,
					)
				}
				fmt.Fprint(w, `{
					"status_code": 1000,
					"status_message": "Success",
					"timestamp": "2026-12-23T00:00:00Z",
					"data": [
						{"id": "LOC01"}
					]
				}`)
			default:
				http.NotFound(w, r)
			}
		},
	))

	return server, &postCalls, &putCalls
}

func TestRegisterWithInitialRegistration(t *testing.T) {
	server, postCalls, putCalls := newRegistrationTestServer(t, false)
	defer server.Close()

	client := NewClient(time.Second)

	result, err := client.RegisterWith(
		server.URL,
		"TOKEN_A",
		"http://localhost:8083",
	)

	if err != nil {
		t.Fatalf("RegisterWith returned error: %v", err)
	}

	if result.RegisteredTok != "TOKEN_C" {
		t.Errorf("expected TOKEN_C, got %s", result.RegisteredTok)
	}

	if result.BootstrapTok != "TOKEN_A" {
		t.Errorf("unexpected bootstrap token: %s", result.BootstrapTok)
	}

	if result.LocationsURL != server.URL+"/ocpi/2.3.0/locations" {
		t.Errorf("unexpected locations URL: %s", result.LocationsURL)
	}
	if *postCalls != 1 {
		t.Errorf("expected one POST, got %d", *postCalls)
	}
	if *putCalls != 0 {
		t.Errorf("expected zero PUT requests, got %d", *putCalls)
	}
}

func TestRegisterWithExistingRegistration(t *testing.T) {
	server, postCalls, putCalls := newRegistrationTestServer(t, true)
	defer server.Close()
	client := NewClient(time.Second)
	result, err := client.RegisterWith(
		server.URL,
		"TOKEN_A",
		"http://localhost:8083",
	)
	if err != nil {
		t.Fatalf("RegisterWith returned error: %v", err)
	}
	if result.RegisteredTok != "TOKEN_C_RENEWED" {
		t.Errorf("expected TOKEN_C_RENEWED, got %s", result.RegisteredTok)
	}
	if *postCalls != 1 {
		t.Errorf("expected one POST, got %d", *postCalls)
	}
	if *putCalls != 1 {
		t.Errorf("expected one PUT, got %d", *putCalls)
	}
}
func TestRegisterWithMissingConfiguration(t *testing.T) {
	client := NewClient(time.Second)
	_, err := client.RegisterWith(
		"",
		"TOKEN_A",
		"http://localhost:8083",
	)
	if err == nil {
		t.Fatal("expected missing CPO URL error")
	}
}
