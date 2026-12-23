package server

import (
	_ "example.com/ocpi-poc/docs/emsp"
	emspservice "example.com/ocpi-poc/internal/emsp"
	"example.com/ocpi-poc/internal/models"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger"
)

// NewEMSPServer will be creating to configuremock emsp echo app
// It registers:
// -GET /
// -GET /emsp/locations
// -GET /emsp/state
// -/swagger/
func NewEMSPServer(
	client *emspservice.Client,
	state models.EMSPKnownEndpoints,
) *echo.Echo {
	e := echo.New()
	// middleware
	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())
	// intilize emsp request handlers
	handler := emspservice.NewAPIHandler(client, state)
	receiver := emspservice.NewLocationReceiver(
		emspservice.NewLocationStore(),
		state.ReceiverToken,
	)
	receiver.RegisterRoutes(e)
	// health check.
	e.GET("/", handler.Home)

	// emsp app endpoints
	e.GET("/emsp/locations", handler.GetLocations)
	e.GET("/emsp/state", handler.GetState)
	// old exixting emsp swagger documentation
	swaggerHandler := echo.WrapHandler(
		httpSwagger.Handler(),
	)
	e.GET("/swagger/", swaggerHandler)
	e.GET("/swagger/*", swaggerHandler)
	return e
}
