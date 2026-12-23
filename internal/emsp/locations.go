package emsp

import (
	"fmt"
	"log"
	"net/http"
	"strings"

	"example.com/ocpi-poc/internal/models"
)

const maxLocationPages = 50

// extracting url with rel="next" from rfc link header.
// this method will give an empty string when no next page exists
func parseNextLink(linkHeader string) string {
	for _, part := range strings.Split(linkHeader, ",") {
		part = strings.TrimSpace(part)

		if !strings.Contains(part, `rel="next"`) {
			continue
		}

		start := strings.Index(part, "<")
		end := strings.Index(part, ">")

		if start >= 0 && end > start {
			return part[start+1 : end]
		}
	}

	return ""
}

// getting all pages of ocpi Locations using already discovered endpoint and registered peer token
// This method aggregates all pages into one ocpi response
func (c *Client) FetchLocations(
	locationsURL string,
	registeredToken string,
) (*models.OCPILocationsReply, error) {

	if strings.TrimSpace(locationsURL) == "" {
		return nil, fmt.Errorf("locations URL is required")
	}

	if strings.TrimSpace(registeredToken) == "" {
		return nil, fmt.Errorf("registered token is required")
	}

	merged := &models.OCPILocationsReply{
		StatusCode:    ocpiSuccessStatusCode,
		StatusMessage: "Success",
		Data:          make([]map[string]any, 0),
	}

	nextURL := locationsURL
	pageCount := 0

	// prevent infinite loops caused by servers repeatedly talking about the the same pagination link.
	visited := make(map[string]struct{})

	for nextURL != "" && pageCount < maxLocationPages {
		if _, exists := visited[nextURL]; exists {
			return nil, fmt.Errorf(
				"pagination cycle detected at %s",
				nextURL,
			)
		}

		visited[nextURL] = struct{}{}
		pageCount++

		var page models.OCPILocationsReply

		// getting current page and its http metadata
		statusCode, headers, err := c.GetJSONWithHeaders(
			nextURL,
			registeredToken,
			&page,
		)

		if err != nil {
			return nil, fmt.Errorf(
				"locations page %d request failed: %w",
				pageCount,
				err,
			)
		}

		// unlike the credentials handshake, the Locations endpoint must return http 200
		if statusCode != http.StatusOK {
			return nil, fmt.Errorf(
				"locations endpoint returned HTTP %d on page %d",
				statusCode,
				pageCount,
			)
		}

		// i correct ocpi response status independently of its HTTP status.
		if page.StatusCode != ocpiSuccessStatusCode {
			return nil, fmt.Errorf(
				"OCPI error %d on page %d: %s",
				page.StatusCode,
				pageCount,
				page.StatusMessage,
			)
		}

		total := headers.Get("X-Total-Count")

		linkHeader := headers.Get("Link")
		next := parseNextLink(linkHeader)

		// adding current now page to aggregated response
		merged.Data = append(merged.Data, page.Data...)

		// Retain the timestamp returned by the latest page.
		merged.Timestamp = page.Timestamp

		log.Printf(
			"eMSP Locations: page %d, received %d locations (X-Total-Count=%s)",
			pageCount,
			len(page.Data),
			total,
		)

		nextURL = next
	}

	// not empty next url means page limit reach happening
	if nextURL != "" {
		return nil, fmt.Errorf(
			"pagination did not finish after %d pages",
			pageCount,
		)
	}

	return merged, nil
}
