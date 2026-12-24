// server package composing the 2 echo apps from their independent handlers
package server

import (
	"net/http"

	_ "example.com/ocpi-poc/docs/cpo"
	"example.com/ocpi-poc/internal/config"
	cposervice "example.com/ocpi-poc/internal/cpo"
	"example.com/ocpi-poc/internal/credentials"
	"example.com/ocpi-poc/internal/discovery"
	"example.com/ocpi-poc/internal/location"
	"example.com/ocpi-poc/internal/models"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger"
)

// building the complete mock cpo echo app. All ospi discovery, credentials and locations routes are hosted by this server
func NewCPOServer(locations []models.Location, tokenStores ...*credentials.TokenStore) *echo.Echo {
	var tokenStore *credentials.TokenStore
	if len(tokenStores) > 0 {
		tokenStore = tokenStores[0]
	}
	return NewCPOServerWithPeerRegistration(locations, tokenStore, nil)
}

// this func accepting cpo token that this cposent to an emsp during the reverse credentials handshake.
func NewCPOServerWithPeerRegistration(locations []models.Location, tokenStore *credentials.TokenStore, senderStore *cposervice.PeerRegistrationStore) *echo.Echo {
	e := echo.New()
	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())
	localLocations := location.NewHandler(locations)
	discoveryHandler := discovery.NewHandler(config.CPOBaseURL())
	if tokenStore == nil {
		tokenStore = credentials.NewTokenStore()
	}
	var additionalAuthorizers []func(string) bool
	if senderStore != nil {
		additionalAuthorizers = append(additionalAuthorizers, senderStore.MatchesSenderTokenAuthorization)
	}
	credentialHandler := credentials.NewHandlerWithBootstrapPolicy(
		tokenStore,
		config.CPOBaseURL(),
		config.TokenRaw(),
		func() bool {
			return !tokenStore.IsRegistered() && (senderStore == nil || !senderStore.IsRegistered())
		},
		additionalAuthorizers...,
	)
	credentialHandler.SetCredentialsTokenProvider(func() string {
		if token := tokenStore.PeerToken(); token != "" {
			return token
		}
		if senderStore != nil && senderStore.IsRegistered() {
			return senderStore.SentToken()
		}
		return ""
	})
	ocpiLocations := location.NewOCPISender(locations)

	e.GET("/", func(c *echo.Context) error {
		return c.String(http.StatusOK, "Mock CPO is running")
	})

	// local demo apis below
	e.GET("/api/locations", localLocations.ListLocations)
	e.GET("/api/locations/:id", localLocations.GetLocation)

	// Discovery is reachable with the bootstrap token before registration and with active peer token afterwards, the handler decides which is valid.
	e.GET(models.OCPIProtocolVersionsPath, discoveryHandler.GetVersions, credentialHandler.AuthMiddleware)
	e.GET(models.OCPIProtocolVersionPath, discoveryHandler.GetVersionDetails, credentialHandler.AuthMiddleware)

	// credentials owns its 4 lifecycle methods. Locations is cpo sender: emsp reads these resources during its Locations synchronization.
	credentialHandler.RegisterRoutes(e)
	locationsRoute := models.OCPIProtocolVersionPath + "/locations"
	e.GET(locationsRoute, ocpiLocations.List, credentialHandler.AuthMiddleware)
	e.GET(locationsRoute+"/:location_id", ocpiLocations.GetLocation, credentialHandler.AuthMiddleware)
	e.GET(locationsRoute+"/:location_id/:evse_uid", ocpiLocations.GetEVSE, credentialHandler.AuthMiddleware)
	e.GET(locationsRoute+"/:location_id/:evse_uid/:connector_id", ocpiLocations.GetConnector, credentialHandler.AuthMiddleware)

	// swagger ui below
	swaggerHandler := echo.WrapHandler(httpSwagger.Handler(
		httpSwagger.InstanceName("cpo"),
		httpSwagger.URL("/swagger/doc.json"),
	))
	e.GET("/swagger/", swaggerHandler)
	e.GET("/swagger/*", swaggerHandler)

	return e
}
