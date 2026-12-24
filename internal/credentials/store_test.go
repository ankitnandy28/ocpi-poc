package credentials

import (
	"strings"
	"testing"
)

func TestValidatePeerWithFlatCredentialsRole(t *testing.T) {
	peer := Credentials{
		Token: "TOKEN_B",
		URL:   "http://localhost:8083/ocpi/versions",
		Roles: []CredentialsRole{
			{
				Role: "EMSP",
				BusinessDetails: BusinessDetails{
					Name: "Mock eMSP (demo)",
				},
				CountryCode: "IN",
				PartyID:     "MSP",
			},
		},
	}

	if err := ValidatePeer(peer); err != nil {
		t.Fatalf("expected valid credentials, got error: %v", err)
	}
}

func TestValidatePeerRejectsMissingToken(t *testing.T) {
	peer := validTestCredentials()

	peer.Token = ""

	if err := ValidatePeer(peer); err == nil {
		t.Fatal("expected error for missing token")
	}
}

func TestValidatePeerRejectsMissingURL(t *testing.T) {
	peer := validTestCredentials()

	peer.URL = ""

	if err := ValidatePeer(peer); err == nil {
		t.Fatal("expected error for missing URL")
	}
}

func TestValidatePeerRejectsEmptyRoles(t *testing.T) {
	peer := validTestCredentials()

	peer.Roles = nil

	if err := ValidatePeer(peer); err == nil {
		t.Fatal("expected error for empty roles")
	}
}

func TestValidatePeerRejectsMissingRole(t *testing.T) {
	peer := validTestCredentials()

	peer.Roles[0].Role = ""

	if err := ValidatePeer(peer); err == nil {
		t.Fatal("expected error for missing role")
	}
}

func TestValidatePeerRejectsMissingBusinessName(t *testing.T) {
	peer := validTestCredentials()

	peer.Roles[0].BusinessDetails.Name = ""

	if err := ValidatePeer(peer); err == nil {
		t.Fatal("expected error for missing business name")
	}
}

func TestValidatePeerRejectsMissingCountryCode(t *testing.T) {
	peer := validTestCredentials()

	peer.Roles[0].CountryCode = ""

	if err := ValidatePeer(peer); err == nil {
		t.Fatal("expected error for missing country code")
	}
}

func TestValidatePeerRejectsMissingPartyID(t *testing.T) {
	peer := validTestCredentials()

	peer.Roles[0].PartyID = ""

	if err := ValidatePeer(peer); err == nil {
		t.Fatal("expected error for missing party ID")
	}
}

func TestValidatePeerAcceptsTokenAt64CharacterLimit(t *testing.T) {
	peer := validTestCredentials()
	peer.Token = strings.Repeat("A", 64)
	if err := ValidatePeer(peer); err != nil {
		t.Fatalf("expected 64-character token to be accepted, got: %v", err)
	}
}

func TestValidatePeerRejectsTokenLongerThan64Characters(t *testing.T) {
	peer := validTestCredentials()
	peer.Token = strings.Repeat("A", 65)

	if err := ValidatePeer(peer); err == nil {
		t.Fatal("expected error for token longer than 64 characters")
	}
}

func TestValidatePeerRejectsWhitespaceInToken(t *testing.T) {
	peer := validTestCredentials()
	peer.Token = "TOKEN WITH SPACE"

	if err := ValidatePeer(peer); err == nil {
		t.Fatal("expected error for whitespace in token")
	}
}

func TestValidatePeerRejectsNonASCIICharacterInToken(t *testing.T) {
	peer := validTestCredentials()
	peer.Token = "TOKEN-₹"

	if err := ValidatePeer(peer); err == nil {
		t.Fatal("expected error for non-ASCII token character")
	}
}

func TestValidatePeerRejectsURLLongerThan255Characters(t *testing.T) {
	peer := validTestCredentials()
	peer.URL = "http://localhost/" + strings.Repeat("a", 250)

	if err := ValidatePeer(peer); err == nil {
		t.Fatal("expected error for URL longer than 255 characters")
	}
}

func validTestCredentials() Credentials {
	return Credentials{
		Token: "TOKEN_B",
		URL:   "http://localhost:8083/ocpi/versions",
		Roles: []CredentialsRole{
			{
				Role: "EMSP",
				BusinessDetails: BusinessDetails{
					Name: "Mock eMSP (demo)",
				},
				CountryCode: "IN",
				PartyID:     "MSP",
			},
		},
	}
}
