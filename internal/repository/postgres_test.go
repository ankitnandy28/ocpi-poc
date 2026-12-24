package repository

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"example.com/ocpi-poc/internal/database"
	"example.com/ocpi-poc/internal/models"
)

// this integration test using a separate, explicitly supplied test database so routine `go test ./...` never modify my demo database
func TestPostgresRepositoryRoundTrip(t *testing.T) {
	databaseURL := os.Getenv("OCPI_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set OCPI_TEST_DATABASE_URL to run PostgreSQL repository integration tests")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	db, err := database.Open(ctx, databaseURL)
	if err != nil {
		t.Fatalf("open test PostgreSQL: %v", err)
	}
	defer db.Close()
	repo := NewPostgres(db.Pool())
	id := fmt.Sprintf("T%s", time.Now().UTC().Format("150405.000"))
	location := models.Location{
		ID:          id,
		Name:        "Repository integration test",
		Address:     "1 Test Road",
		City:        "Bengaluru",
		Country:     "IND",
		Latitude:    12.9,
		Longitude:   77.5,
		LastUpdated: "2025-01-01T00:00:00Z",
		EVSEs: []models.EVSE{{
			UID:         "EVSE-TEST",
			Status:      "AVAILABLE",
			LastUpdated: "2025-01-01T00:00:00Z",
			Connectors: []models.Connector{{
				ID:          "1",
				Standard:    "IEC_62196_T2",
				Format:      "SOCKET",
				PowerType:   "AC_3_PHASE",
				MaxVoltage:  230,
				MaxAmperage: 32,
				MaxKW:       22,
				LastUpdated: "2025-01-01T00:00:00Z",
			}},
		}},
	}
	if err := repo.UpsertCPOLocation(ctx, "IN", "TST", location); err != nil {
		t.Fatalf("UpsertCPOLocation: %v", err)
	}
	defer func() {
		_, _ = db.Pool().Exec(context.Background(), `DELETE FROM cpo_locations WHERE country_code='IN' AND party_id='TST' AND location_id=$1`, id)
	}()
	cpoLocations, err := repo.LoadCPOLocations(ctx, "IN", "TST")
	if err != nil {
		t.Fatalf("LoadCPOLocations: %v", err)
	}
	if len(cpoLocations) != 1 || cpoLocations[0].EVSEs[0].Connectors[0].MaxKW != 22 {
		t.Fatalf("unexpected CPO round-trip result: %+v", cpoLocations)
	}
	emspLocation := models.OCPILocation{
		CountryCode: "IN",
		PartyID:     "TST",
		ID:          id,
		Address:     "1 Test Road",
		City:        "Bengaluru",
		Country:     "IND",
		Coordinates: models.OCPICoordinates{Latitude: "12.900000", Longitude: "77.500000"},
		TimeZone:    "Asia/Kolkata",
		LastUpdated: "2025-01-01T00:00:00Z",
		EVSEs: []models.OCPIEVSE{{
			UID:         "EVSE-TEST",
			Status:      "AVAILABLE",
			LastUpdated: "2025-01-01T00:00:00Z",
			Connectors: []models.OCPIConnector{{
				ID:               "1",
				Standard:         "IEC_62196_T2",
				Format:           "SOCKET",
				PowerType:        "AC_3_PHASE",
				MaxVoltage:       230,
				MaxAmperage:      32,
				MaxElectricPower: 22000,
				LastUpdated:      "2025-01-01T00:00:00Z",
			}},
		}},
	}
	if err := repo.UpsertEMSPLocation(ctx, emspLocation); err != nil {
		t.Fatalf("UpsertEMSPLocation: %v", err)
	}
	defer func() {
		_, _ = db.Pool().Exec(context.Background(), `DELETE FROM emsp_locations WHERE country_code='IN' AND party_id='TST' AND location_id=$1`, id)
	}()
	emspLocations, err := repo.LoadEMSPLocations(ctx)
	if err != nil {
		t.Fatalf("LoadEMSPLocations: %v", err)
	}
	found := false
	for _, stored := range emspLocations {
		if stored.ID == id && stored.PartyID == "TST" {
			found = len(stored.EVSEs) == 1 && len(stored.EVSEs[0].Connectors) == 1
		}
	}
	if !found {
		t.Fatalf("eMSP Location was not restored with nested EVSE/Connector: %+v", emspLocations)
	}
}

func TestPostgresCredentialPersistenceRoundTrip(t *testing.T) {
	databaseURL := os.Getenv("OCPI_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set OCPI_TEST_DATABASE_URL to run PostgreSQL repository integration tests")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	db, err := database.Open(ctx, databaseURL)
	if err != nil {
		t.Fatalf("open test PostgreSQL: %v", err)
	}
	defer db.Close()
	repo := NewPostgres(db.Pool())
	defer func() {
		_ = repo.DeleteCPOTokenState(context.Background())
		_ = repo.DeleteEMSPRegistration(context.Background())
	}()

	peer := models.OCPICredentials{
		Token: "TOKEN_B",
		URL:   "http://localhost:8083/ocpi/versions",
		Roles: []models.OCPIRole{{
			Role:            "EMSP",
			BusinessDetails: models.OCPIPartyBusinessDetails{Name: "Test eMSP"},
			CountryCode:     "IN",
			PartyID:         "TST",
		}},
	}
	peerCiphertext := []byte("test-encrypted-peer-token")
	issuedHash := make([]byte, 32)
	for i := range issuedHash {
		issuedHash[i] = byte(i + 1)
	}
	issuedCiphertext := []byte("test-encrypted-issued-token")
	if err := repo.SaveCPOTokenState(ctx, peer, peerCiphertext, issuedCiphertext, issuedHash); err != nil {
		t.Fatalf("SaveCPOTokenState: %v", err)
	}
	loadedPeer, loadedPeerCiphertext, loadedIssuedCiphertext, loadedIssuedHash, found, err := repo.LoadCPOTokenState(ctx)
	if err != nil {
		t.Fatalf("LoadCPOTokenState: %v", err)
	}
	if !found || loadedPeer.Token != "" || loadedPeer.Roles[0].PartyID != "TST" {
		t.Fatalf("unexpected restored peer Credentials: found=%v peer=%+v", found, loadedPeer)
	}
	if string(loadedPeerCiphertext) != string(peerCiphertext) || string(loadedIssuedCiphertext) != string(issuedCiphertext) || string(loadedIssuedHash) != string(issuedHash) {
		t.Fatal("CPO token ciphertext/hash did not round-trip")
	}

	registration := models.EMSPKnownEndpoints{
		BaseURL:      "http://localhost:8081",
		LocationsURL: "http://localhost:8081/ocpi/2.2.1/locations",
		CPOCredentials: models.OCPICredentials{
			Token: "MUST_NOT_BE_PERSISTED",
			URL:   "http://localhost:8081/ocpi/versions",
			Roles: []models.OCPIRole{{
				Role:            "CPO",
				BusinessDetails: models.OCPIPartyBusinessDetails{Name: "Test CPO"},
				CountryCode:     "IN",
				PartyID:         "DEM",
			}},
		},
	}
	cpoTokenCiphertext := []byte("test-encrypted-cpo-token")
	cpoTokenHash := make([]byte, 32)
	for i := range cpoTokenHash {
		cpoTokenHash[i] = byte(255 - i)
	}
	if err := repo.SaveEMSPRegistration(ctx, registration, cpoTokenCiphertext, cpoTokenHash); err != nil {
		t.Fatalf("SaveEMSPRegistration: %v", err)
	}
	loadedRegistration, loadedTokenCiphertext, loadedTokenHash, found, err := repo.LoadEMSPRegistration(ctx)
	if err != nil {
		t.Fatalf("LoadEMSPRegistration: %v", err)
	}
	if !found || loadedRegistration.BaseURL != registration.BaseURL || loadedRegistration.LocationsURL != registration.LocationsURL {
		t.Fatalf("unexpected restored eMSP registration: found=%v state=%+v", found, loadedRegistration)
	}
	if loadedRegistration.CPOCredentials.Token != "" {
		t.Fatal("CPO bootstrap token was persisted in Credentials JSON")
	}
	if string(loadedTokenCiphertext) != string(cpoTokenCiphertext) || string(loadedTokenHash) != string(cpoTokenHash) {
		t.Fatal("eMSP token ciphertext/hash did not round-trip")
	}
}

func TestPostgresEMSPPeerCredentialsRoundTrip(t *testing.T) {
	databaseURL := os.Getenv("OCPI_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set OCPI_TEST_DATABASE_URL to run PostgreSQL repository integration tests")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	db, err := database.Open(ctx, databaseURL)
	if err != nil {
		t.Fatalf("open test PostgreSQL: %v", err)
	}
	defer db.Close()
	repo := NewPostgres(db.Pool())
	defer func() { _ = repo.DeleteEMSPPeerCredentials(context.Background()) }()
	peer := models.OCPICredentials{
		Token: "TEST_CPO_TOKEN",
		URL:   "http://localhost:8081/ocpi/versions",
		Roles: []models.OCPIRole{{Role: "CPO", BusinessDetails: models.OCPIPartyBusinessDetails{Name: "Test CPO"}, CountryCode: "IN", PartyID: "TST"}},
	}
	peerCiphertext := []byte("encrypted-peer-token")
	issuedCiphertext := []byte("encrypted-issued-token")
	peerHash := make([]byte, 32)
	issuedHash := make([]byte, 32)
	for i := range peerHash {
		peerHash[i] = byte(i + 1)
		issuedHash[i] = byte(255 - i)
	}
	if err := repo.SaveEMSPPeerCredentials(ctx, peer, peerCiphertext, peerHash, issuedCiphertext, issuedHash); err != nil {
		t.Fatalf("SaveEMSPPeerCredentials: %v", err)
	}
	loadedPeer, loadedPeerCiphertext, loadedPeerHash, loadedIssuedCiphertext, loadedIssuedHash, found, err := repo.LoadEMSPPeerCredentials(ctx)
	if err != nil {
		t.Fatalf("LoadEMSPPeerCredentials: %v", err)
	}
	if !found || loadedPeer.Token != "" || loadedPeer.Roles[0].PartyID != "TST" {
		t.Fatalf("unexpected restored eMSP peer Credentials: found=%v peer=%+v", found, loadedPeer)
	}
	if string(loadedPeerCiphertext) != string(peerCiphertext) || string(loadedIssuedCiphertext) != string(issuedCiphertext) || string(loadedPeerHash) != string(peerHash) || string(loadedIssuedHash) != string(issuedHash) {
		t.Fatal("eMSP peer Credentials token material did not round-trip")
	}
}

func TestParseTimestamp(t *testing.T) {
	if _, err := parseTimestamp("2025-01-01T00:00:00Z"); err != nil {
		t.Fatalf("expected RFC3339 timestamp to parse: %v", err)
	}
	if _, err := parseTimestamp("not-a-timestamp"); err == nil {
		t.Fatal("expected invalid timestamp to be rejected")
	}
}
func TestRepositoryRejectsNilReceiver(t *testing.T) {
	var repo *Postgres
	ctx := context.Background()
	if _, err := repo.LoadCPOLocations(ctx, "IN", "DEM"); err == nil {
		t.Fatal("expected nil repository to return an error")
	}
	if err := repo.UpsertEMSPLocation(ctx, models.OCPILocation{}); err == nil {
		t.Fatal("expected nil repository write to return an error")
	}
	if _, _, _, _, _, err := repo.LoadCPOTokenState(ctx); err == nil {
		t.Fatal("expected nil repository Credentials read to return an error")
	}
	if err := repo.DeleteCPOTokenState(ctx); err == nil {
		t.Fatal("expected nil repository Credentials delete to return an error")
	}
	if _, _, _, _, err := repo.LoadEMSPRegistration(ctx); err == nil {
		t.Fatal("expected nil repository registration read to return an error")
	}
	if err := repo.DeleteEMSPRegistration(ctx); err == nil {
		t.Fatal("expected nil repository registration delete to return an error")
	}
	if _, _, _, _, _, _, err := repo.LoadEMSPPeerCredentials(ctx); err == nil {
		t.Fatal("expected nil repository eMSP peer Credentials load to return an error")
	}
	if err := repo.DeleteEMSPPeerCredentials(ctx); err == nil {
		t.Fatal("expected nil repository eMSP peer Credentials delete to return an error")
	}
}
func TestPostgresCPOSenderRegistrationAndRotationRoundTrip(t *testing.T) {
	databaseURL := os.Getenv("OCPI_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set OCPI_TEST_DATABASE_URL to run PostgreSQL repository integration tests")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	db, err := database.Open(ctx, databaseURL)
	if err != nil {
		t.Fatalf("open test PostgreSQL: %v", err)
	}
	defer db.Close()
	repo := NewPostgres(db.Pool())
	defer func() { _ = repo.DeleteCPOSenderRegistration(context.Background()) }()

	initialPeer := models.OCPICredentials{
		URL:   "http://emsp.example.test/ocpi/versions",
		Roles: []models.OCPIRole{{Role: "EMSP", BusinessDetails: models.OCPIPartyBusinessDetails{Name: "Test eMSP"}, CountryCode: "IN", PartyID: "MSP"}},
	}
	initialSentCiphertext := []byte("initial-sent-token-ciphertext")
	initialSentHash := make([]byte, 32)
	for i := range initialSentHash {
		initialSentHash[i] = byte(i + 1)
	}
	if err := repo.SaveCPOSenderPending(ctx, initialPeer, initialSentCiphertext, initialSentHash); err != nil {
		t.Fatalf("save pending CPO sender registration: %v", err)
	}
	initialPeer.Token = "EMSP_ISSUED_INITIAL"
	initialPeerCiphertext := []byte("initial-peer-token-ciphertext")
	initialPeerHash := make([]byte, 32)
	for i := range initialPeerHash {
		initialPeerHash[i] = byte(255 - i)
	}
	if err := repo.CompleteCPOSenderRegistration(ctx, initialPeer, initialPeerCiphertext, initialPeerHash); err != nil {
		t.Fatalf("complete initial CPO sender registration: %v", err)
	}

	pendingCiphertext := []byte("pending-sent-token-ciphertext")
	pendingHash := make([]byte, 32)
	for i := range pendingHash {
		pendingHash[i] = byte(i + 3)
	}
	if err := repo.SaveCPOSenderPendingRotation(ctx, pendingCiphertext, pendingHash); err != nil {
		t.Fatalf("save pending CPO token rotation: %v", err)
	}
	_, _, _, _, _, restoredPendingCiphertext, restoredPendingHash, registered, found, err := repo.LoadCPOSenderRegistration(ctx)
	if err != nil {
		t.Fatalf("load pending CPO token rotation: %v", err)
	}
	if !found || !registered || string(restoredPendingCiphertext) != string(pendingCiphertext) || string(restoredPendingHash) != string(pendingHash) {
		t.Fatal("pending token rotation did not round-trip through PostgreSQL")
	}

	updatedPeer := initialPeer
	updatedPeer.Token = "EMSP_ISSUED_ROTATED"
	updatedPeerCiphertext := []byte("updated-peer-token-ciphertext")
	updatedPeerHash := make([]byte, 32)
	for i := range updatedPeerHash {
		updatedPeerHash[i] = byte(100 + i)
	}
	if err := repo.CompleteCPOSenderRotation(ctx, updatedPeer, updatedPeerCiphertext, updatedPeerHash); err != nil {
		t.Fatalf("complete CPO token rotation: %v", err)
	}
	_, sentCiphertext, sentHash, peerCiphertext, peerHash, pendingAfter, pendingHashAfter, registered, found, err := repo.LoadCPOSenderRegistration(ctx)
	if err != nil {
		t.Fatalf("load completed CPO token rotation: %v", err)
	}
	if !found || !registered || string(sentCiphertext) != string(pendingCiphertext) || string(sentHash) != string(pendingHash) {
		t.Fatal("pending CPO token was not promoted to active token")
	}
	if string(peerCiphertext) != string(updatedPeerCiphertext) || string(peerHash) != string(updatedPeerHash) {
		t.Fatal("updated eMSP token material was not persisted")
	}
	if len(pendingAfter) != 0 || len(pendingHashAfter) != 0 {
		t.Fatal("pending token fields were not cleared after successful rotation")
	}
}
