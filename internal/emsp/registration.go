// Package emsp implements the eMSP-side OCPI client, registration and receiver flows.
package emsp

import (
	"fmt"
	"strings"
	"time"

	"example.com/ocpi-poc/internal/credentials"
	"example.com/ocpi-poc/internal/models"
)

const (
	supportedOCPIRegistrationVersion = models.OCPIProtocolVersion
	// DefaultReceiverToken is the demonstration token the eMSP presents to the CPO.
	// Use a generated secret from configuration outside this local POC.
	DefaultReceiverToken = "TOKEN_B"
	emspReceiverToken    = DefaultReceiverToken
)

// RegisterWith performs the eMSP-initiated OCPI Credentials handshake. It
// discovers the CPO endpoints, obtains the CPO credentials, registers or
// updates the eMSP, and verifies the token returned by the CPO.
// baseURL is the CPO base URL, bootstrapToken is the out-of-band onboarding
// token, and emspBaseURL is the eMSP Versions URL advertised to the CPO.
func (c *Client) RegisterWith(
	baseURL string,
	bootstrapToken string,
	emspBaseURL string,
) (models.EMSPKnownEndpoints, error) {

	out := models.EMSPKnownEndpoints{
		BaseURL:       baseURL,
		BootstrapTok:  bootstrapToken,
		ReceiverToken: emspReceiverToken,
	}
	baseURL = strings.TrimRight(baseURL, "/")
	emspBaseURL = strings.TrimRight(emspBaseURL, "/")
	if baseURL == "" {
		return out, fmt.Errorf("cpo base url is required")
	}
	if bootstrapToken == "" {
		return out, fmt.Errorf("bootstrap token is required")
	}
	if emspBaseURL == "" {
		return out, fmt.Errorf("emsp base url is required")
	}
	// first step: discover which ocpi version the cpo supports. The emsp must use the url returned by discovery.
	versionURL, err := c.DiscoverVersionURL(
		baseURL,
		bootstrapToken,
		supportedOCPIRegistrationVersion,
	)
	if err != nil {
		return out, fmt.Errorf("step 1, version discovery: %w", err)
	}
	// second step get module urls and select the cpo endpoints needed for onboarding and the first data exchange
	endpoints, err := c.DiscoverEndpoints(versionURL, bootstrapToken)
	if err != nil {
		return out, fmt.Errorf("step 2, endpoint discovery: %w", err)
	}
	credentialsURL, err := FindEndpointURL(endpoints, "credentials")
	if err != nil {
		return out, fmt.Errorf("step 2: %w", err)
	}
	locationsURL, err := FindEndpointURL(endpoints, "locations")
	if err != nil {
		return out, fmt.Errorf("step 2: %w", err)
	}
	out.LocationsURL = locationsURL

	// third step getting cpo party details. The bootstrap token is removed
	// from the object before it is retained as registration metadata.
	var existingCredentials models.OCPICredentialsReply
	if err := c.GetJSON(
		credentialsURL,
		bootstrapToken,
		&existingCredentials,
	); err != nil {
		return out, fmt.Errorf("step 3, GET credentials: %w", err)
	}
	if existingCredentials.StatusCode != ocpiSuccessStatusCode {
		return out, fmt.Errorf(
			"step 3, GET credentials: OCPI status %d (%s)",
			existingCredentials.StatusCode,
			existingCredentials.Status,
		)
	}
	out.CPOCredentials = existingCredentials.Data
	// The bootstrap token is a shared onboarding secret. Do not carry it into
	// the registration record that will be persisted by the eMSP.
	out.CPOCredentials.Token = ""
	// fourth step preparing emsp party identity and its own credentials receiver url.
	//
	// TOKEN_B is emsp's token sent to the cpo.
	// the token returned by cpo becomes RegisteredTok.
	request := models.OCPICredentialsRequest{
		Token: out.ReceiverToken,
		URL:   emspBaseURL + models.OCPIProtocolVersionsPath,
		Roles: []models.OCPICredentialsRequestRole{
			{
				Role: "EMSP",
				BusinessDetails: models.OCPIPartyBusinessDetails{
					Name: "Mock eMSP (demo)",
				},
				CountryCode: "IN",
				PartyID:     "MSP",
			},
		},
	}
	var postReply models.OCPICredentialsReply
	postErr := c.PostJSON(
		credentialsURL,
		bootstrapToken,
		request,
		&postReply,
	)
	switch {
	case postErr != nil:
		return out, fmt.Errorf(
			"step 4, POST credentials: %w",
			postErr,
		)
	case postReply.StatusCode == ocpiSuccessStatusCode:
		// First-time registration succeeded.
		out.RegisteredTok = postReply.Data.Token
	case postReply.StatusCode == credentials.StatusAlreadyRegistered:
		// Existing registration: request a fresh token using PUT.
		var putReply models.OCPICredentialsReply
		if err := c.PutJSON(
			credentialsURL,
			bootstrapToken,
			request,
			&putReply,
		); err != nil {
			return out, fmt.Errorf(
				"step 4, PUT credentials: %w",
				err,
			)
		}
		if putReply.StatusCode != ocpiSuccessStatusCode {
			return out, fmt.Errorf(
				"step 4, PUT credentials: OCPI status %d (%s)",
				putReply.StatusCode,
				putReply.Status,
			)
		}
		out.RegisteredTok = putReply.Data.Token
	default:
		return out, fmt.Errorf(
			"step 4, POST credentials: unexpected OCPI status %d (%s)",
			postReply.StatusCode,
			postReply.Status,
		)
	}
	// success registration without token is wrong
	if out.RegisteredTok == "" {
		return out, fmt.Errorf(
			"step 4: CPO returned an empty registered token",
		)
	}

	// fifth step making authenticated request with the newly issued token. This confirm registration produced a usable datamodule credential
	var locationsReply models.OCPILocationsReply
	if err := c.GetJSON(
		out.LocationsURL,
		out.RegisteredTok,
		&locationsReply,
	); err != nil {
		return out, fmt.Errorf(
			"step 5, GET locations with registered token: %w",
			err,
		)
	}
	if locationsReply.StatusCode != ocpiSuccessStatusCode {
		return out, fmt.Errorf(
			"step 5, registered token rejected: OCPI status %d (%s)",
			locationsReply.StatusCode,
			locationsReply.StatusMessage,
		)
	}
	return out, nil
}

// retrying emsp initiatedcredentials handshake while cpo is starting. A successful call returns immediately; otherwise final error includes last failure observed
func (c *Client) RegisterWithRetry(
	baseURL string,
	bootstrapToken string,
	emspBaseURL string,
	attempts int,
	delay time.Duration,
) (models.EMSPKnownEndpoints, error) {
	if attempts < 1 {
		attempts = 1
	}
	if delay <= 0 {
		delay = time.Second
	}
	var lastErr error
	for attempt := 1; attempt <= attempts; attempt++ {
		state, err := c.RegisterWith(baseURL, bootstrapToken, emspBaseURL)
		if err == nil {
			return state, nil
		}
		lastErr = err
		if attempt < attempts {
			time.Sleep(delay)
		}
	}
	return models.EMSPKnownEndpoints{}, fmt.Errorf("registration failed after %d attempts: %w", attempts, lastErr)
}
