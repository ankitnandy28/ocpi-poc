package cpo

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"example.com/ocpi-poc/internal/models"
	"example.com/ocpi-poc/internal/ocpi"
)

func TestCredentialsSenderRegistration(t *testing.T) {
	var cpoToken string
	var cpoVersionsURL string
	var postSeen bool
	var peerTokenVerified bool

	peer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get(ocpi.RequestIDHeader) == "" || r.Header.Get(ocpi.CorrelationIDHeader) == "" {
			t.Errorf("request %s %s missing OCPI message IDs", r.Method, r.URL.Path)
		}
		if r.URL.Path == "/ocpi/versions" && r.Method == http.MethodGet {
			token := decodeTestToken(r.Header.Get("Authorization"))
			if token == "EMSP_BOOTSTRAP" {
				w.Header().Set("Content-Type", "application/json")
				_, _ = fmt.Fprintf(w, `{"status_code":1000,"data":[{"version":"2.2.1","url":%q}]}`, "http://"+r.Host+"/ocpi/2.2.1")
				return
			}
			if token == "EMSP_ISSUED" {
				peerTokenVerified = true
				w.Header().Set("Content-Type", "application/json")
				_, _ = fmt.Fprintf(w, `{"status_code":1000,"data":[{"version":"2.2.1","url":%q}]}`, "http://"+r.Host+"/ocpi/2.2.1")
				return
			}
			http.Error(w, `{"status_code":2004}`, http.StatusUnauthorized)
			return
		}
		if r.URL.Path == "/ocpi/2.2.1" && r.Method == http.MethodGet {
			w.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprintf(w, `{"status_code":1000,"data":{"version":"2.2.1","endpoints":[{"identifier":"credentials","role":"RECEIVER","url":%q},{"identifier":"locations","role":"RECEIVER","url":%q}]}}`, "http://"+r.Host+"/ocpi/2.2.1/credentials", "http://"+r.Host+"/ocpi/2.2.1/locations")
			return
		}
		if r.URL.Path == "/ocpi/2.2.1/credentials" && r.Method == http.MethodPost {
			if decodeTestToken(r.Header.Get("Authorization")) != "EMSP_BOOTSTRAP" {
				t.Errorf("POST used unexpected bootstrap token")
			}
			var request models.OCPICredentials
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				t.Errorf("decode registration body: %v", err)
			}
			cpoToken = request.Token
			if request.URL != cpoVersionsURL || len(request.Roles) != 1 || request.Roles[0].Role != "CPO" {
				t.Errorf("unexpected CPO Credentials request: %+v", request)
			}
			postSeen = true
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(models.OCPICredentialsReply{
				StatusCode: 1000,
				Data:       models.OCPICredentials{Token: "EMSP_ISSUED", URL: "http://" + r.Host + "/ocpi/versions", Roles: []models.OCPIRole{{Role: "EMSP", BusinessDetails: models.OCPIPartyBusinessDetails{Name: "Demo eMSP"}, CountryCode: "IN", PartyID: "MSP"}}},
			})
			return
		}
		http.NotFound(w, r)
	}))
	defer peer.Close()

	cpoServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if decodeTestToken(r.Header.Get("Authorization")) != cpoToken {
			t.Errorf("peer did not use the CPO token during discovery: %s", r.Header.Get("Authorization"))
		}
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/ocpi/versions" {
			_, _ = fmt.Fprintf(w, `{"status_code":1000,"data":[{"version":"2.2.1","url":%q}]}`, "http://"+r.Host+"/ocpi/2.2.1")
			return
		}
		if r.URL.Path == "/ocpi/2.2.1" {
			_, _ = fmt.Fprint(w, `{"status_code":1000,"data":{"version":"2.2.1","endpoints":[{"identifier":"credentials","role":"RECEIVER","url":"http://cpo.test/credentials"},{"identifier":"locations","role":"SENDER","url":"http://cpo.test/locations"}]}}`)
			return
		}
		http.NotFound(w, r)
	}))
	defer cpoServer.Close()
	cpoVersionsURL = cpoServer.URL + "/ocpi/versions"

	store := NewPeerRegistrationStore()
	sender := NewCredentialsSender(store, 2*time.Second)
	if err := sender.Register(context.Background(), peer.URL, "EMSP_BOOTSTRAP", cpoServer.URL); err != nil {
		t.Fatalf("register with peer: %v", err)
	}
	if !postSeen {
		t.Fatal("sender did not POST Credentials")
	}
	if !peerTokenVerified {
		t.Fatal("sender did not verify the eMSP-issued token")
	}
	if !store.IsRegistered() || store.PeerToken() != "EMSP_ISSUED" {
		t.Fatal("sender registration state was not completed")
	}
}

func decodeTestToken(header string) string {
	parts := strings.Fields(header)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Token") {
		return ""
	}
	decoded, err := base64.StdEncoding.DecodeString(parts[1])
	if err != nil {
		return ""
	}
	return string(decoded)
}

func TestCredentialsSenderGetUpdateAndUnregister(t *testing.T) {
	ctx := context.Background()
	var store *PeerRegistrationStore
	currentSentToken := ""
	currentPeerToken := "EMSP_ISSUED_INITIAL"
	peerDeleted := false

	cpoServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if store == nil || !store.MatchesSenderTokenAuthorization(r.Header.Get("Authorization")) {
			http.Error(w, `{"status_code":2004}`, http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/ocpi/versions":
			_, _ = fmt.Fprintf(w, `{"status_code":1000,"data":[{"version":"2.2.1","url":%q}]}`, "http://"+r.Host+"/ocpi/2.2.1")
		case "/ocpi/2.2.1":
			_, _ = fmt.Fprintf(w, `{"status_code":1000,"data":{"version":"2.2.1","endpoints":[{"identifier":"credentials","role":"RECEIVER","url":%q},{"identifier":"locations","role":"SENDER","url":%q}]}}`, "http://"+r.Host+"/ocpi/2.2.1/credentials", "http://"+r.Host+"/ocpi/2.2.1/locations")
		default:
			http.NotFound(w, r)
		}
	}))
	defer cpoServer.Close()

	var peerURL string
	peer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if peerDeleted {
			http.Error(w, `{"status_code":2004}`, http.StatusUnauthorized)
			return
		}
		if decodeTestToken(r.Header.Get("Authorization")) != currentPeerToken {
			http.Error(w, `{"status_code":2004}`, http.StatusUnauthorized)
			return
		}
		if r.Header.Get(ocpi.RequestIDHeader) == "" || r.Header.Get(ocpi.CorrelationIDHeader) == "" {
			t.Errorf("%s %s missing OCPI message IDs", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/ocpi/versions":
			_, _ = fmt.Fprintf(w, `{"status_code":1000,"data":[{"version":"2.2.1","url":%q}]}`, peerURL+"/ocpi/2.2.1")
		case r.Method == http.MethodGet && r.URL.Path == "/ocpi/2.2.1":
			_, _ = fmt.Fprintf(w, `{"status_code":1000,"data":{"version":"2.2.1","endpoints":[{"identifier":"credentials","role":"RECEIVER","url":%q}]}}`, peerURL+"/ocpi/2.2.1/credentials")
		case r.Method == http.MethodGet && r.URL.Path == "/ocpi/2.2.1/credentials":
			_ = json.NewEncoder(w).Encode(models.OCPICredentialsReply{StatusCode: 1000, Data: models.OCPICredentials{
				Token: currentPeerToken, URL: peerURL + "/ocpi/versions",
				Roles: []models.OCPIRole{{Role: "EMSP", BusinessDetails: models.OCPIPartyBusinessDetails{Name: "Lifecycle eMSP"}, CountryCode: "IN", PartyID: "MSP"}},
			}})
		case r.Method == http.MethodPut && r.URL.Path == "/ocpi/2.2.1/credentials":
			var request models.OCPICredentials
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				t.Errorf("decode PUT Credentials: %v", err)
				http.Error(w, "invalid JSON", http.StatusBadRequest)
				return
			}
			if request.Token == "" || request.Token == currentSentToken {
				t.Errorf("PUT did not provide a replacement CPO token")
			}
			// During PUT, the eMSP validates the new CPO token by fetching CPO
			// Versions. The CPO must temporarily accept the pending token.
			versionsReq, _ := http.NewRequest(http.MethodGet, cpoServer.URL+"/ocpi/versions", nil)
			versionsReq.Header.Set("Authorization", senderAuthorizationHeader(request.Token))
			versionsResp, err := http.DefaultClient.Do(versionsReq)
			if err != nil {
				t.Errorf("validate pending CPO token: %v", err)
			} else {
				versionsResp.Body.Close()
				if versionsResp.StatusCode != http.StatusOK {
					t.Errorf("CPO rejected pending token during PUT validation: HTTP %d", versionsResp.StatusCode)
				}
			}
			currentSentToken = request.Token
			currentPeerToken = "EMSP_ISSUED_AFTER_PUT"
			_ = json.NewEncoder(w).Encode(models.OCPICredentialsReply{StatusCode: 1000, Data: models.OCPICredentials{
				Token: currentPeerToken, URL: peerURL + "/ocpi/versions",
				Roles: []models.OCPIRole{{Role: "EMSP", BusinessDetails: models.OCPIPartyBusinessDetails{Name: "Lifecycle eMSP"}, CountryCode: "IN", PartyID: "MSP"}},
			}})
		case r.Method == http.MethodDelete && r.URL.Path == "/ocpi/2.2.1/credentials":
			peerDeleted = true
			_ = json.NewEncoder(w).Encode(models.OCPIResponse{StatusCode: 1000})
		default:
			http.NotFound(w, r)
		}
	}))
	defer peer.Close()
	peerURL = peer.URL

	store = NewPeerRegistrationStore()
	initialSentToken, err := store.PrepareSentToken(ctx, peer.URL+"/ocpi/versions")
	if err != nil {
		t.Fatalf("prepare initial sent token: %v", err)
	}
	currentSentToken = initialSentToken
	if err := store.Complete(ctx, models.OCPICredentials{
		Token: currentPeerToken, URL: peer.URL + "/ocpi/versions",
		Roles: []models.OCPIRole{{Role: "EMSP", BusinessDetails: models.OCPIPartyBusinessDetails{Name: "Lifecycle eMSP"}, CountryCode: "IN", PartyID: "MSP"}},
	}); err != nil {
		t.Fatalf("complete initial registration: %v", err)
	}

	sender := NewCredentialsSender(store, 2*time.Second)
	got, err := sender.GetCredentials(ctx)
	if err != nil {
		t.Fatalf("GET peer Credentials: %v", err)
	}
	if got.Token != "EMSP_ISSUED_INITIAL" {
		t.Fatalf("GET returned peer token %q", got.Token)
	}

	if err := sender.UpdateCredentials(ctx, cpoServer.URL); err != nil {
		t.Fatalf("PUT peer Credentials: %v", err)
	}
	if !store.IsRegistered() || store.PeerToken() != "EMSP_ISSUED_AFTER_PUT" || store.SentToken() != currentSentToken {
		t.Fatal("CPO store did not commit both replacement tokens")
	}

	if err := sender.Unregister(ctx); err != nil {
		t.Fatalf("DELETE peer Credentials: %v", err)
	}
	if store.IsRegistered() || store.Peer() != nil || !peerDeleted {
		t.Fatal("CPO registration was not removed after successful DELETE")
	}
}
