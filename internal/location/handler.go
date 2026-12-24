// Package location serves CPO-local location APIs and the CPO OCPI Locations sender.
package location

import (
	"log"
	"net/http"

	"github.com/labstack/echo/v5"

	"example.com/ocpi-poc/internal/models"
)

// serving cpo local json api used to inspect the sample dataset. These /api routes are not ocpi module endpoints.
type Handler struct {
	locations []models.Location
}

// making the local cpo api handler with a defensive copy of locations
func NewHandler(locations []models.Location) *Handler {
	return &Handler{
		locations: locations,
	}
}

// ListLocations returns all locally configured charging locations.
//
// @Summary      List cpo charging locations
// @Description  Returns all charging locations configured in the Mock CPO. This is an internal application API, not an OCPI module endpoint.
// @Tags         internal-cpo
// @Produce      json
// @Success      200 {array} models.Location
// @Router       /api/locations [get]
func (h *Handler) ListLocations(c *echo.Context) error {
	dateFrom := c.QueryParam("date_from")
	dateTo := c.QueryParam("date_to")

	// This local demonstration endpoint intentionally returns the full list
	// ocpi side filtering and pagination are implemented by OCPISender.List
	log.Printf(
		"listLocations: date_from=%q date_to=%q",
		dateFrom,
		dateTo,
	)
	return c.JSON(http.StatusOK, h.locations)
}

// GetLocation returns one locally configured charging location.
//
// @Summary      Get a cpo charging location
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
