package credentials

import "testing"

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
