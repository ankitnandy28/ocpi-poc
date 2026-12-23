package location

import (
	"log"
	"net/http"

	"github.com/labstack/echo/v5"

	"example.com/ocpi-poc/internal/models"
)

// handler for cpo location api requests.
type Handler struct {
	locations []models.Location
}

// making location handler with my locations i added
func NewHandler(locations []models.Location) *Handler {
	return &Handler{
		locations: locations,
	}
}

// ListLocations returns all locally configured charging locations.
//
// @Summary      List CPO charging locations
// @Description  Returns all charging locations configured in the Mock CPO. This is an internal application API, not an OCPI module endpoint.
// @Tags         internal-cpo
// @Produce      json
// @Success      200 {array} models.Location
// @Router       /api/locations [get]
func (h *Handler) ListLocations(c *echo.Context) error {
	dateFrom := c.QueryParam("date_from")
	dateTo := c.QueryParam("date_to")

	// data filteringnot implemented yet in mock cpo api.
	// preserving the existing behaviour for now
	log.Printf(
		"listLocations: date_from=%q date_to=%q",
		dateFrom,
		dateTo,
	)

	return c.JSON(http.StatusOK, h.locations)
}

// GetLocation returns one locally configured charging location.
//
// @Summary      Get a CPO charging location
// @Description  Returns one charging location using its local Location ID. This is an internal application API, not an OCPI module endpoint.
// @Tags         internal-cpo
// @Produce      json
// @Param        id path string true "Location ID, for example LOC01"
// @Success      200 {object} models.Location
// @Failure      404 {object} models.ErrorReply
// @Router       /api/locations/{id} [get]
func (h *Handler) GetLocation(c *echo.Context) error {
	id := c.Param("id")

	for _, loc := range h.locations {
		if loc.ID == id {
			return c.JSON(http.StatusOK, loc)
		}
	}

	return c.JSON(http.StatusNotFound, models.ErrorReply{
		Error: "location not found",
	})
}
