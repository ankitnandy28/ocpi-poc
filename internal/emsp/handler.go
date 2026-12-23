package emsp

import (
	"log"
	"net/http"

	"example.com/ocpi-poc/internal/models"
	"github.com/labstack/echo/v5"
)

// APIHandler handles the Mock eMSP's local demonstration endpoints.
type APIHandler struct {
	client *Client
	state  *RuntimeState
}

func NewAPIHandler(client *Client, state *RuntimeState) *APIHandler {
	return &APIHandler{client: client, state: state}
}

func (h *APIHandler) Home(c *echo.Context) error {
	return c.String(http.StatusOK, "Mock eMSP is running")
}

// GetLocations fetches all locations from the registered CPO.
//
// @Summary      Get locations through OCPI
// @Description  Fetches the CPO's Locations module using the registered token and follows pagination links.
// @Tags         emsp-locations
// @Produce      json
// @Success      200 {object} models.EMSPReply
// @Failure      503 {object} models.ErrorReply "eMSP has not registered with a CPO yet"
// @Failure      502 {object} models.ErrorReply "Upstream OCPI request failed"
// @Router       /emsp/locations [get]
func (h *APIHandler) GetLocations(c *echo.Context) error {
	state := h.state.Get()
	if state.LocationsURL == "" || state.RegisteredTok == "" {
		return c.JSON(http.StatusServiceUnavailable, models.ErrorReply{Error: "eMSP has not completed OCPI registration"})
	}

	reply, err := h.client.FetchLocations(state.LocationsURL, state.RegisteredTok)
	if err != nil {
		log.Printf("eMSP: failed to retrieve locations: %v", err)
		return c.JSON(http.StatusBadGateway, models.ErrorReply{Error: err.Error()})
	}

	ids := make([]string, 0, len(reply.Data))
	for _, item := range reply.Data {
		if id, ok := item["id"].(string); ok {
			ids = append(ids, id)
		}
	}
	log.Printf("eMSP received %d locations: %v", len(reply.Data), ids)

	return c.JSON(http.StatusOK, models.EMSPReply{
		ReceivedFrom:  state.LocationsURL,
		LocationCount: len(reply.Data),
		LocationIDs:   ids,
		OCPIReply:     *reply,
	})
}

// GetState provides non-secret registration information for local debugging.
//
// @Summary      Get eMSP registration state
// @Tags         emsp
// @Produce      json
// @Success      200 {object} map[string]string
// @Router       /emsp/state [get]
func (h *APIHandler) GetState(c *echo.Context) error {
	state := h.state.Get()
	return c.JSON(http.StatusOK, map[string]string{
		"base_url":      state.BaseURL,
		"locations_url": state.LocationsURL,
	})
}
