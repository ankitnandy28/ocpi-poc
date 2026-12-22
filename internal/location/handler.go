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

// NewHandler will make location handler with my locations i provided
func NewHandler(locations []models.Location) *Handler {
	return &Handler{
		locations: locations,
	}
}

// ListLocations returns all available CPO locations.
//
// @Summary      List all locations
// @Description  Returns every charging location the CPO knows about.
// @Tags         locations
// @Produce      json
// @Param        date_from query string false "Start timestamp (RFC3339; currently accepted but not applied)"
// @Param        date_to   query string false "End timestamp (RFC3339; currently accepted but not applied)"
// @Success      200 {array} models.Location
// @Router       /api/locations [get]

// GET /api/locations
func (h *Handler) ListLocations(c *echo.Context) error {
	dateFrom := c.QueryParam("date_from")
	dateTo := c.QueryParam("date_to")

	// Date filtering is not implemented in the original CPO API.
	// Preserve the existing behaviour for now.
	log.Printf(
		"listLocations: date_from=%q date_to=%q",
		dateFrom,
		dateTo,
	)

	return c.JSON(http.StatusOK, h.locations)
}

// GetLocation returns a single location using its ID.
//
// @Summary      Get one location
// @Description  Returns one location by its ID.
// @Tags         locations
// @Produce      json
// @Param        id path string true "Location ID, for example LOC01"
// @Success      200 {object} models.Location
// @Failure      404 {object} models.ErrorReply
// @Router       /api/locations/{id} [get]

// GET /api/locations/:id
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
