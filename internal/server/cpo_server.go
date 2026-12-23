package server

import (
	"net/http"

	_ "example.com/ocpi-poc/docs/cpo"
	"example.com/ocpi-poc/internal/config"
	"example.com/ocpi-poc/internal/credentials"
	"example.com/ocpi-poc/internal/discovery"
	"example.com/ocpi-poc/internal/location"
	"example.com/ocpi-poc/internal/models"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger"
)

// NewCPOServer builds the complete Mock CPO Echo application. All OCPI
// Discovery, Credentials and Locations routes are hosted by this server.
func NewCPOServer(locations []models.Location) *echo.Echo {
	e := echo.New()
	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())

	localLocations := location.NewHandler(locations)
	discoveryHandler := discovery.NewHandler(config.CPOBaseURL())
	credentialHandler := credentials.NewHandler(
		credentials.NewTokenStore(),
		config.CPOBaseURL(),
		config.TokenRaw(),
	)
	ocpiLocations := location.NewOCPISender(locations)

	e.GET("/", func(c *echo.Context) error {
		return c.String(http.StatusOK, "Mock CPO is running")
	})

	// Local demonstration APIs.
	e.GET("/api/locations", localLocations.ListLocations)
	e.GET("/api/locations/:id", localLocations.GetLocation)

	// Public OCPI Discovery endpoints.
	e.GET("/ocpi/versions", discoveryHandler.GetVersions)
	e.GET("/ocpi/2.3.0", discoveryHandler.GetVersionDetails)

	// Authenticated OCPI module endpoints.
	credentialHandler.RegisterRoutes(e)
	e.GET("/ocpi/2.3.0/locations", ocpiLocations.List, credentialHandler.AuthMiddleware)

	// Swagger UI.
	swaggerHandler := echo.WrapHandler(httpSwagger.Handler(
		httpSwagger.InstanceName("cpo"),
		httpSwagger.URL("/swagger/doc.json"),
	))
	e.GET("/swagger/", swaggerHandler)
	e.GET("/swagger/*", swaggerHandler)

	return e
}
