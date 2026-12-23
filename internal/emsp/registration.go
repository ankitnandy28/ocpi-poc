package emsp

import (
	"fmt"
	"strings"
	"time"

	"example.com/ocpi-poc/internal/credentials"
	"example.com/ocpi-poc/internal/models"
)

const (
	supportedOCPIRegistrationVersion = "2.3.0"
	// DefaultReceiverToken is the demonstration token the eMSP presents to the CPO.
	// Use a generated secret from configuration outside this local POC.
	DefaultReceiverToken = "TOKEN_B"
	emspReceiverToken    = DefaultReceiverToken
)

// registerWith will do ocpi credentials registration handshake.
// it discover supported ocpi version and required endpoints, getting cpo credentials,
// it register emsp using post, or Put when already registered, and then correct issued token
// baseURL is ocpi base url of the cpo
// bootstrapToken is starting shared token.
// emspBaseURL is public base url mentioned by emsp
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
		return out, fmt.Errorf("CPO base URL is required")
	}
	if bootstrapToken == "" {
		return out, fmt.Errorf("bootstrap token is required")
	}
	if emspBaseURL == "" {
		return out, fmt.Errorf("eMSP base URL is required")
	}
	// Step 1: Discover the supported OCPI 2.3.0 version.
	versionURL, err := c.DiscoverVersionURL(
		baseURL,
		bootstrapToken,
		supportedOCPIRegistrationVersion,
	)
	if err != nil {
		return out, fmt.Errorf("step 1, version discovery: %w", err)
	}
	// Step 2: Discover the Credentials and Locations endpoints.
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

	// Step 3: Retrieve the CPO's existing credentials.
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

	// Step 4: Prepare the eMSP credentials request.
	//
	// TOKEN_B is the eMSP's token sent to the CPO.
	// The token returned by the CPO becomes RegisteredTok.
	request := models.OCPICredentialsRequest{
		Token: out.ReceiverToken,
		URL:   emspBaseURL + "/ocpi/versions",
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

	// A successful registration without a token is invalid.
	if out.RegisteredTok == "" {
		return out, fmt.Errorf(
			"step 4: CPO returned an empty registered token",
		)
	}

	// Step 5: Verify the registered token against Locations.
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

// RegisterWithRetry retries the outbound Credentials handshake while the CPO
// is starting. The actual HTTP/discovery implementation remains in this package.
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
