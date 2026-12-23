package server

import (
	_ "example.com/ocpi-poc/docs/emsp"
	emspservice "example.com/ocpi-poc/internal/emsp"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger"
)

// NewEMSPServer builds the Mock eMSP Echo application, including its public
// OCPI Discovery and Locations receiver endpoints.
func NewEMSPServer(client *emspservice.Client, state *emspservice.RuntimeState, publicBaseURL string) *echo.Echo {
	e := echo.New()
	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())

	apiHandler := emspservice.NewAPIHandler(client, state)
	discoveryHandler := emspservice.NewDiscoveryHandler(publicBaseURL)
	receiver := emspservice.NewLocationReceiver(
		emspservice.NewLocationStore(),
		state.Get().ReceiverToken,
	)

	e.GET("/", apiHandler.Home)
	e.GET("/emsp/locations", apiHandler.GetLocations)
	e.GET("/emsp/state", apiHandler.GetState)

	// Public OCPI Discovery must be available before the eMSP registers with a CPO.
	e.GET("/ocpi/versions", discoveryHandler.GetVersions)
	e.GET("/ocpi/2.3.0", discoveryHandler.GetVersionDetails)

	// OCPI Locations receiver routes are authenticated with TOKEN_B.
	receiver.RegisterRoutes(e)

	swaggerHandler := echo.WrapHandler(httpSwagger.Handler(
		httpSwagger.InstanceName("swagger"),
		httpSwagger.URL("/swagger/doc.json"),
	))
	e.GET("/swagger/", swaggerHandler)
	e.GET("/swagger/*", swaggerHandler)
	return e
}
