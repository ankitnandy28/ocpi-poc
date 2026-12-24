package cpo

import (
	"context"
	"encoding/base64"
	"testing"

	"example.com/ocpi-poc/internal/models"
)

func TestPeerRegistrationStoreLifecycle(t *testing.T) {
	store := NewPeerRegistrationStore()
	sentToken, err := store.PrepareSentToken(context.Background(), "http://emsp.example.test/ocpi/versions")
	if err != nil {
		t.Fatalf("prepare sender token: %v", err)
	}
	if sentToken == "" || store.IsRegistered() || !store.HasPendingRegistration() {
		t.Fatal("expected a pending registration with a generated sender token")
	}
	header := "Token " + base64.StdEncoding.EncodeToString([]byte(sentToken))
	if !store.MatchesSenderTokenAuthorization(header) {
		t.Fatal("CPO did not accept its own token sent to the eMSP")
	}
	peer := models.OCPICredentials{
		Token: "EMSP_ISSUED_TOKEN_123",
		URL:   "http://emsp.example.test/ocpi/versions",
		Roles: []models.OCPIRole{{
			Role: "EMSP", BusinessDetails: models.OCPIPartyBusinessDetails{Name: "Demo eMSP"}, CountryCode: "IN", PartyID: "MSP",
		}},
	}
	if err := store.Complete(context.Background(), peer); err != nil {
		t.Fatalf("complete registration: %v", err)
	}
	if !store.IsRegistered() || store.HasPendingRegistration() {
		t.Fatal("expected registration to be complete")
	}
	if store.PeerToken() != peer.Token {
		t.Fatal("eMSP-issued token was not retained for outbound requests")
	}
	if store.MatchesSenderTokenAuthorization("Token " + base64.StdEncoding.EncodeToString([]byte(peer.Token))) {
		t.Fatal("eMSP-issued token must not be accepted as the CPO sender token")
	}
}

func TestPeerRegistrationStoreTokenRotation(t *testing.T) {
	ctx := context.Background()
	store := NewPeerRegistrationStore()
	initialToken, err := store.PrepareSentToken(ctx, "http://emsp.example.test/ocpi/versions")
	if err != nil {
		t.Fatalf("prepare initial token: %v", err)
	}
	initialPeer := models.OCPICredentials{
		Token: "EMSP_ISSUED_INITIAL",
		URL:   "http://emsp.example.test/ocpi/versions",
		Roles: []models.OCPIRole{{Role: "EMSP", BusinessDetails: models.OCPIPartyBusinessDetails{Name: "Demo eMSP"}, CountryCode: "IN", PartyID: "MSP"}},
	}
	if err := store.Complete(ctx, initialPeer); err != nil {
		t.Fatalf("complete initial registration: %v", err)
	}
	pendingToken, err := store.PrepareSentTokenRotation(ctx)
	if err != nil {
		t.Fatalf("prepare token rotation: %v", err)
	}
	if pendingToken == initialToken || store.SentToken() != initialToken {
		t.Fatal("pending token must differ from active token until rotation completes")
	}
	if !store.MatchesSenderTokenAuthorization(senderAuthorizationHeader(initialToken)) || !store.MatchesSenderTokenAuthorization(senderAuthorizationHeader(pendingToken)) {
		t.Fatal("CPO must accept both active and pending token during peer validation")
	}
	updatedPeer := models.OCPICredentials{
		Token: "EMSP_ISSUED_ROTATED",
		URL:   "http://emsp.example.test/ocpi/versions",
		Roles: initialPeer.Roles,
	}
	if err := store.CompleteSentTokenRotation(ctx, updatedPeer); err != nil {
		t.Fatalf("complete token rotation: %v", err)
	}
	if store.SentToken() != pendingToken || store.PeerToken() != updatedPeer.Token {
		t.Fatal("rotation did not promote both replacement tokens")
	}
	if store.MatchesSenderTokenAuthorization(senderAuthorizationHeader(initialToken)) {
		t.Fatal("old CPO token remained valid after successful rotation")
	}
	if !store.MatchesSenderTokenAuthorization(senderAuthorizationHeader(pendingToken)) {
		t.Fatal("new CPO token was not retained after successful rotation")
	}
}

func TestPeerRegistrationStoreCanCancelTokenRotation(t *testing.T) {
	ctx := context.Background()
	store := NewPeerRegistrationStore()
	initialToken, err := store.PrepareSentToken(ctx, "http://emsp.example.test/ocpi/versions")
	if err != nil {
		t.Fatalf("prepare initial token: %v", err)
	}
	if err := store.Complete(ctx, models.OCPICredentials{
		Token: "EMSP_ISSUED_INITIAL", URL: "http://emsp.example.test/ocpi/versions",
		Roles: []models.OCPIRole{{Role: "EMSP", BusinessDetails: models.OCPIPartyBusinessDetails{Name: "Demo eMSP"}, CountryCode: "IN", PartyID: "MSP"}},
	}); err != nil {
		t.Fatalf("complete initial registration: %v", err)
	}
	pendingToken, err := store.PrepareSentTokenRotation(ctx)
	if err != nil {
		t.Fatalf("prepare token rotation: %v", err)
	}
	if err := store.CancelSentTokenRotation(ctx); err != nil {
		t.Fatalf("cancel token rotation: %v", err)
	}
	if store.SentToken() != initialToken || store.MatchesSenderTokenAuthorization(senderAuthorizationHeader(pendingToken)) {
		t.Fatal("cancelled token rotation changed active credentials or kept pending token valid")
	}
}
