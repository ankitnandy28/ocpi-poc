package server

import (
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger"

	_ "example.com/ocpi-poc/docs/cpo"

	"example.com/ocpi-poc/internal/location"
	"example.com/ocpi-poc/internal/models"
)

// NewCPOServer creates and configures the Mock CPO Echo application.
//
// It registers:
// - GET /
// - GET /api/locations
// -GET /api/locations/:id
// -/swagger/
func NewCPOServer(locations []models.Location) *echo.Echo {
	e := echo.New()

	// middalware
	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())

	// ocation handlers
	locationHandler := location.NewHandler(locations)

	// health check or home page
	e.GET("/", func(c *echo.Context) error {
		return c.String(http.StatusOK, "Mock CPO is running")
	})

	// cpo location apis
	e.GET("/api/locations", locationHandler.ListLocations)
	e.GET("/api/locations/:id", locationHandler.GetLocation)

	// existing swagger documentation.
	// Echo.WrapHandler will allow existing net/http-based third party
	// swagger handler to work inside echo application.
	swaggerHandler := echo.WrapHandler(
		httpSwagger.Handler(
			httpSwagger.InstanceName("cpo"),
			httpSwagger.URL("/swagger/doc.json"),
		),
	)
	e.GET("/swagger/", swaggerHandler)
	e.GET("/swagger/*", swaggerHandler)
	return e
}
