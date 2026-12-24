package emsp

import (
	"fmt"
	"log"
	"net/http"
	"strings"

	"example.com/ocpi-poc/internal/models"
)

const maxLocationPages = 50

// extracting rel="next" target from http link header
// empty result means the current page is the final page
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

// following the cpo locations pagination links using the registered peer token and aggregates the pages into one response for the local emsp api.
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
	// Keeping visited url set: a malformed peer could point rel="next" back to current page or to an earlier page forever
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
		// fetch the page with headers because X-Total-Count and link are http metadata, not fields inside the ocpi json response envelope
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
		// unlike credentials onboarding, a successful locations data request must use http 200 as well as ocpi status_code 1000
		if statusCode != http.StatusOK {
			return nil, fmt.Errorf(
				"locations endpoint returned HTTP %d on page %d",
				statusCode,
				pageCount,
			)
		}
		// Check ocpi status_code separately: http 200 alone does not mean the operation succeeded at the ocpi protocol level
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
		// append this page only after both http and ocpi-level success checks pass
		merged.Data = append(merged.Data, page.Data...)
		// retain the timestamp returned by the latest page
		merged.Timestamp = page.Timestamp
		log.Printf(
			"eMSP Locations: page %d, received %d locations (X-Total-Count=%s)",
			pageCount,
			len(page.Data),
			total,
		)
		nextURL = next
	}

	//remaining next link after maxLocationPages shows the peer returned more pages than this client is willing to follow in one request
	if nextURL != "" {
		return nil, fmt.Errorf(
			"pagination did not finish after %d pages",
			pageCount,
		)
	}
	return merged, nil
}
