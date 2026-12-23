package credentials

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"example.com/ocpi-poc/internal/models"
	"github.com/labstack/echo/v5"
)

func TestCredentialsRegistrationDiscoversPeerAndRotatesToken(t *testing.T) {
	peer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Token "+base64.StdEncoding.EncodeToString([]byte("TOKEN_B")) {
			t.Errorf("unexpected peer discovery authorization header: %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/ocpi/versions":
			fmt.Fprintf(w, `{"status_code":1000,"timestamp":"2026-12-24T00:00:00Z","data":[{"version":"2.3.0","url":%q}]}`, "http://"+r.Host+"/ocpi/2.3.0")
		case "/ocpi/2.3.0":
			fmt.Fprintf(w, `{"status_code":1000,"timestamp":"2026-12-24T00:00:00Z","data":{"version":"2.3.0","endpoints":[{"identifier":"locations","role":"RECEIVER","url":%q}]}}`, "http://"+r.Host+"/ocpi/2.3.0/locations")
		default:
			http.NotFound(w, r)
		}
	}))
	defer peer.Close()

	store := NewTokenStore()
	handler := NewHandler(store, "http://localhost:8081", "BOOTSTRAP_A")
	e := echo.New()
	handler.RegisterRoutes(e)

	payload := models.OCPICredentials{
		Token: "TOKEN_B",
		URL:   peer.URL + "/ocpi/versions",
		Roles: []models.OCPIRole{{
			Role:            "EMSP",
			BusinessDetails: models.OCPIPartyBusinessDetails{Name: "Test eMSP"},
			PartyID:         "MSP",
			CountryCode:     "IN",
		}},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}

	post := func(method string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, credentialsRoute, strings.NewReader(string(body)))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", authorizationHeader("BOOTSTRAP_A"))
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
		return rec
	}

	first := post(http.MethodPost)
	if first.Code != http.StatusOK {
		t.Fatalf("first POST: expected 200, got %d: %s", first.Code, first.Body.String())
	}
	var firstReply struct {
		StatusCode int                    `json:"status_code"`
		Data       models.OCPICredentials `json:"data"`
	}
	if err := json.Unmarshal(first.Body.Bytes(), &firstReply); err != nil {
		t.Fatal(err)
	}
	if firstReply.StatusCode != StatusSuccess || firstReply.Data.Token == "" {
		t.Fatalf("unexpected first registration response: %+v", firstReply)
	}
	firstToken := firstReply.Data.Token

	second := post(http.MethodPost)
	if second.Code != http.StatusMethodNotAllowed {
		t.Fatalf("second POST: expected 405, got %d: %s", second.Code, second.Body.String())
	}

	updated := post(http.MethodPut)
	if updated.Code != http.StatusOK {
		t.Fatalf("PUT: expected 200, got %d: %s", updated.Code, updated.Body.String())
	}
	var updatedReply struct {
		StatusCode int                    `json:"status_code"`
		Data       models.OCPICredentials `json:"data"`
	}
	if err := json.Unmarshal(updated.Body.Bytes(), &updatedReply); err != nil {
		t.Fatal(err)
	}
	if updatedReply.StatusCode != StatusSuccess || updatedReply.Data.Token == "" {
		t.Fatalf("unexpected update response: %+v", updatedReply)
	}
	if updatedReply.Data.Token == firstToken {
		t.Fatal("PUT should issue a replacement token")
	}

	deleteRec := post(http.MethodDelete)
	if deleteRec.Code != http.StatusOK {
		t.Fatalf("DELETE: expected 200, got %d: %s", deleteRec.Code, deleteRec.Body.String())
	}
	if store.IsRegistered() {
		t.Fatal("DELETE should clear the registration")
	}
}
