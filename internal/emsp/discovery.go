package emsp

import (
	"fmt"
	"strings"

	"example.com/ocpi-poc/internal/models"
)

const ocpiSuccessStatusCode = 1000

// below func gets peer versions list and returns the url shown for requested ospi protocol version
func (c *Client) DiscoverVersionURL(
	baseURL string,
	rawToken string,
	targetVersion string,
) (string, error) {
	if strings.TrimSpace(baseURL) == "" {
		return "", fmt.Errorf("OCPI base URL is required")
	}
	if strings.TrimSpace(targetVersion) == "" {
		return "", fmt.Errorf("target OCPI version is required")
	}
	versionsURL := strings.TrimRight(baseURL, "/") + models.OCPIProtocolVersionsPath
	var reply models.OCPIVersionsReply
	if err := c.GetJSON(versionsURL, rawToken, &reply); err != nil {
		return "", fmt.Errorf("versions discovery failed: %w", err)
	}
	if reply.StatusCode != ocpiSuccessStatusCode {
		message := reply.StatusMessage
		if message == "" {
			message = reply.Status
		}
		return "", fmt.Errorf(
			"versions discovery returned OCPI status %d: %s",
			reply.StatusCode,
			message,
		)
	}
	for _, version := range reply.Data {
		if version.Version == targetVersion {
			if strings.TrimSpace(version.URL) == "" {
				return "", fmt.Errorf(
					"OCPI version %s has an empty URL",
					targetVersion,
				)
			}
			return version.URL, nil
		}
	}
	return "", fmt.Errorf(
		"OCPI version %s is not supported by the server",
		targetVersion,
	)
}

// getting module url's from a peer Version details response.
func (c *Client) DiscoverEndpoints(
	versionURL string,
	rawToken string,
) ([]models.OCPIEndpoint, error) {
	if strings.TrimSpace(versionURL) == "" {
		return nil, fmt.Errorf("OCPI version URL is required")
	}
	var reply models.OCPIVersionDetailsReply
	if err := c.GetJSON(versionURL, rawToken, &reply); err != nil {
		return nil, fmt.Errorf("version details discovery failed: %w", err)
	}
	if reply.StatusCode != ocpiSuccessStatusCode {
		message := reply.StatusMessage
		if message == "" {
			message = reply.Status
		}
		return nil, fmt.Errorf(
			"version details returned OCPI status %d: %s",
			reply.StatusCode,
			message,
		)
	}
	if len(reply.Data.Endpoints) == 0 {
		return nil, fmt.Errorf("OCPI version has no advertised endpoints")
	}
	return reply.Data.Endpoints, nil
}

// below func giving url's named module in version details
// the identifier is case-insensitive, for example, "credentials" or "locations"
func FindEndpointURL(
	endpoints []models.OCPIEndpoint,
	identifier string,
) (string, error) {
	if strings.TrimSpace(identifier) == "" {
		return "", fmt.Errorf("endpoint identifier is required")
	}
	for _, endpoint := range endpoints {
		if strings.EqualFold(endpoint.Identifier, identifier) {
			if strings.TrimSpace(endpoint.URL) == "" {
				return "", fmt.Errorf(
					"endpoint %s has an empty URL",
					identifier,
				)
			}
			return endpoint.URL, nil
		}
	}
	return "", fmt.Errorf(
		"OCPI endpoint %q was not advertised",
		identifier,
	)
}
