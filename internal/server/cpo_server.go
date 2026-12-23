package server

import (
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger"

	_ "example.com/ocpi-poc/docs/cpo"

	"example.com/ocpi-poc/internal/config"
	"example.com/ocpi-poc/internal/discovery"
	"example.com/ocpi-poc/internal/location"
	"example.com/ocpi-poc/internal/models"
)

// belowfunction is creating and configuring mock cpo echo app

// It registers:
// -GET /
// -GET /api/locations
// -GET /api/locations/:id
// -GET /ocpi/versions
// -GET /ocpi/2.3.0
// -/swagger/
func NewCPOServer(locations []models.Location) *echo.Echo {
	e := echo.New()

	// Middleware
	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())

	// Location handler
	locationHandler := location.NewHandler(locations)

	// OCPI discovery handler
	discoveryHandler := discovery.NewHandler(config.CPOBaseURL())

	// Health check
	e.GET("/", func(c *echo.Context) error {
		return c.String(http.StatusOK, "Mock CPO is running")
	})

	// CPO location APIs
	e.GET("/api/locations", locationHandler.ListLocations)
	e.GET("/api/locations/:id", locationHandler.GetLocation)

	// Public OCPI discovery endpoints
	e.GET("/ocpi/versions", discoveryHandler.GetVersions)
	e.GET("/ocpi/2.3.0", discoveryHandler.GetVersionDetails)

	// Existing Swagger documentation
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
