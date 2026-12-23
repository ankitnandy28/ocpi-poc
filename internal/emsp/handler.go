package emsp

import (
	"log"
	"net/http"

	"github.com/labstack/echo/v5"

	"example.com/ocpi-poc/internal/models"
)

// to handling incoming requests to mock emsp app
type APIHandler struct {
	client *Client
	state  models.EMSPKnownEndpoints
}

// made emsp handler with its dependencies
func NewAPIHandler(
	client *Client,
	state models.EMSPKnownEndpoints,
) *APIHandler {
	return &APIHandler{
		client: client,
		state:  state,
	}
}

// to get emsp health check response

// GET /
func (h *APIHandler) Home(c *echo.Context) error {
	return c.String(
		http.StatusOK,
		"Mock eMSP is running",
	)
}

// getting all charging locations through pastly discovered ocpi locations endpoint

// GET /emsp/locations
func (h *APIHandler) GetLocations(c *echo.Context) error {
	reply, err := h.client.FetchLocations(
		h.state.LocationsURL,
		h.state.RegisteredTok,
	)

	if err != nil {
		log.Printf("eMSP: failed to retrieve locations: %v", err)

		return c.JSON(
			http.StatusBadGateway,
			models.ErrorReply{
				Error: err.Error(),
			},
		)
	}

	// colleting location ids for response summary
	ids := make([]string, 0, len(reply.Data))

	for _, location := range reply.Data {
		if id, ok := location["id"].(string); ok {
			ids = append(ids, id)
		}
	}

	log.Printf(
		"eMSP received %d locations: %v",
		len(reply.Data),
		ids,
	)

	return c.JSON(
		http.StatusOK,
		models.EMSPReply{
			ReceivedFrom:  h.state.LocationsURL,
			LocationCount: len(reply.Data),
			LocationIDs:   ids,
			OCPIReply:     *reply,
		},
	)
}

// getting registration information useful for debugging.
//
// GET /emsp/state
// tokens not include from this response
func (h *APIHandler) GetState(c *echo.Context) error {
	return c.JSON(
		http.StatusOK,
		map[string]any{
			"base_url":      h.state.BaseURL,
			"locations_url": h.state.LocationsURL,
		},
	)
}
