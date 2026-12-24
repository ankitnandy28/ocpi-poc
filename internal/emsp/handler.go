package emsp

import (
	"encoding/json"
	"log"
	"net/http"

	"example.com/ocpi-poc/internal/models"
	"github.com/labstack/echo/v5"
)

// handling mock emsp's local demonstration endpoints
type APIHandler struct {
	client *Client
	state  *RuntimeState
	store  *LocationStore
}

// building local emsp demonstration api and its data dependencies
func NewAPIHandler(client *Client, state *RuntimeState, stores ...*LocationStore) *APIHandler {
	var store *LocationStore
	if len(stores) > 0 {
		store = stores[0]
	}
	return &APIHandler{client: client, state: state, store: store}
}

// below func is small health endpoint used by demo launcher
func (h *APIHandler) Home(c *echo.Context) error {
	return c.String(http.StatusOK, "Mock eMSP is running")
}

// GetLocations fetches every page from the registered CPO, validates each ocpi
// response, continuing received Location hierarchy and returns a local summary
//
// @Summary      Get locations through ocpi
// @Description  Fetches the cpo locations module using the registered token and follows pagination links.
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
		if h.store != nil {
			payload, marshalErr := json.Marshal(item)
			if marshalErr != nil {
				return c.JSON(http.StatusBadGateway, models.ErrorReply{Error: "could not encode received Location"})
			}
			var location models.OCPILocation
			if decodeErr := json.Unmarshal(payload, &location); decodeErr != nil {
				return c.JSON(http.StatusBadGateway, models.ErrorReply{Error: "CPO returned an invalid Location object"})
			}
			if storeErr := h.store.PutLocation(location); storeErr != nil {
				log.Printf("eMSP: could not persist Location %q: %v", location.ID, storeErr)
				return c.JSON(http.StatusInternalServerError, models.ErrorReply{Error: "could not persist received Location"})
			}
		}
	}
	log.Printf("eMSP received and stored %d locations: %v", len(reply.Data), ids)
	return c.JSON(http.StatusOK, models.EMSPReply{
		ReceivedFrom:  state.LocationsURL,
		LocationCount: len(reply.Data),
		LocationIDs:   ids,
		OCPIReply:     *reply,
	})
}

// GetState provides non secret registration information for local debugging.
//
// @Summary      Get emsp registration state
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
