package database

import (
	"strings"
	"testing"
)

func TestSplitSQLStatements(t *testing.T) {
	source := `CREATE TABLE one (id INTEGER PRIMARY KEY);
		CREATE TABLE two (id INTEGER PRIMARY KEY);
		`
	got := splitSQLStatements(source)
	if len(got) != 2 {
		t.Fatalf("splitSQLStatements returned %d statements, want 2", len(got))
	}
	if got[0] != "CREATE TABLE one (id INTEGER PRIMARY KEY)" {
		t.Fatalf("first statement = %q", got[0])
	}
}

func TestSplitSQLStatementsIgnoresEmptyParts(t *testing.T) {
	got := splitSQLStatements(" ; \n CREATE TABLE one (id INTEGER); ;; ")
	if len(got) != 1 {
		t.Fatalf("splitSQLStatements returned %d statements, want 1", len(got))
	}
}
func TestInitialMigrationDefinesCPOAndEMSPPersistenceTables(t *testing.T) {
	contents, err := migrationFiles.ReadFile("migrations/001_initial_schema.sql")
	if err != nil {
		t.Fatal(err)
	}
	requiredTables := []string{
		"cpo_peer_credentials",
		"cpo_locations",
		"cpo_evses",
		"cpo_connectors",
		"emsp_registration",
		"emsp_locations",
		"emsp_evses",
		"emsp_connectors",
	}
	for _, table := range requiredTables {
		needle := "CREATE TABLE IF NOT EXISTS " + table
		if !strings.Contains(string(contents), needle) {
			t.Errorf("initial migration does not define %s", table)
		}
	}
}

func TestSecondMigrationDefinesEMSPSymmetricCredentialsTable(t *testing.T) {
	contents, err := migrationFiles.ReadFile("migrations/002_emsp_peer_credentials.sql")
	if err != nil {
		t.Fatal(err)
	}
	requiredColumns := []string{
		"CREATE TABLE IF NOT EXISTS emsp_peer_credentials",
		"peer_token_ciphertext",
		"peer_token_hash",
		"issued_token_ciphertext",
		"issued_token_hash",
	}
	for _, required := range requiredColumns {
		if !strings.Contains(string(contents), required) {
			t.Errorf("second migration is missing %q", required)
		}
	}
}

func TestThirdMigrationDefinesCPOOutboundCredentialsTable(t *testing.T) {
	contents, err := migrationFiles.ReadFile("migrations/003_cpo_emsp_registration.sql")
	if err != nil {
		t.Fatal(err)
	}
	requiredColumns := []string{
		"CREATE TABLE IF NOT EXISTS cpo_emsp_registration",
		"sent_token_ciphertext",
		"sent_token_hash",
		"peer_token_ciphertext",
		"peer_token_hash",
		"is_registered",
	}
	for _, required := range requiredColumns {
		if !strings.Contains(string(contents), required) {
			t.Errorf("third migration is missing %q", required)
		}
	}
}

func TestFourthMigrationDefinesPendingCPOCredentialRotation(t *testing.T) {
	contents, err := migrationFiles.ReadFile("migrations/004_cpo_sender_token_rotation.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, required := range []string{
		"pending_sent_token_ciphertext",
		"pending_sent_token_hash",
		"cpo_emsp_pending_token_pair_check",
	} {
		if !strings.Contains(string(contents), required) {
			t.Errorf("fourth migration is missing %q", required)
		}
	}
}
func TestFifthMigrationAddsEncryptedCPOIssuedTokenColumn(t *testing.T) {
	contents, err := migrationFiles.ReadFile("migrations/005_cpo_issued_token_ciphertext.sql")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(contents), "issued_token_ciphertext BYTEA") {
		t.Fatal("fifth migration does not add the encrypted issued-token column")
	}
	if !strings.Contains(string(contents), "ADD COLUMN IF NOT EXISTS") {
		t.Fatal("fifth migration must be safe to apply when the column already exists")
	}
}
