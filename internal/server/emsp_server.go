package server

import (
	_ "example.com/ocpi-poc/docs/emsp"
	emspservice "example.com/ocpi-poc/internal/emsp"
	"example.com/ocpi-poc/internal/models"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger"
)

// building mock emsp echo app. The compatibility constructor keeps existing tests and callers working.
// the executable uses NewEMSPServerWithPeerCredentials for helping credentials support
func NewEMSPServer(client *emspservice.Client, state *emspservice.RuntimeState, publicBaseURL string, stores ...*emspservice.LocationStore) *echo.Echo {
	var locationStore *emspservice.LocationStore
	if len(stores) > 0 {
		locationStore = stores[0]
	}
	peerCredentialsStore := emspservice.NewPeerCredentialsStore(state.Get().ReceiverToken)
	return NewEMSPServerWithPeerCredentials(client, state, publicBaseURL, locationStore, peerCredentialsStore)
}

// building both emsp receiver modules and applying the peer-issued token to authenticated ocpi data routes
func NewEMSPServerWithPeerCredentials(client *emspservice.Client, state *emspservice.RuntimeState, publicBaseURL string, locationStore *emspservice.LocationStore, peerCredentialsStore *emspservice.PeerCredentialsStore) *echo.Echo {
	e := echo.New()
	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())

	if locationStore == nil {
		locationStore = emspservice.NewLocationStore()
	}
	if peerCredentialsStore == nil {
		peerCredentialsStore = emspservice.NewPeerCredentialsStore(state.Get().ReceiverToken)
	}
	apiHandler := emspservice.NewAPIHandler(client, state, locationStore)
	discoveryHandler := emspservice.NewDiscoveryHandler(publicBaseURL)
	receiver := emspservice.NewLocationReceiver(
		locationStore,
		state.Get().ReceiverToken,
		peerCredentialsStore.AuthorizesData,
	)
	credentialsReceiver := emspservice.NewCredentialsReceiver(peerCredentialsStore, publicBaseURL, client)

	e.GET("/", apiHandler.Home)
	e.GET("/emsp/locations", apiHandler.GetLocations)
	e.GET("/emsp/state", apiHandler.GetState)

	// Discovery advertises the eMSP's receiver endpoints. The receiver middleware
	// accepts the bootstrap token only until a peer registration replaces it.
	e.GET(models.OCPIProtocolVersionsPath, discoveryHandler.GetVersions, receiver.RequestMiddleware)
	e.GET(models.OCPIProtocolVersionPath, discoveryHandler.GetVersionDetails, receiver.RequestMiddleware)

	// Credentials is symmetric in ocpi, which meaning emsp can receive registration, update, query and delete requests from another party
	credentialsReceiver.RegisterRoutes(e)

	// these routes receive cpo Location/evse/Connector Put and Patch updates
	// they are different from /emsp/locations, which pulls data from cpo
	receiver.RegisterRoutes(e)

	swaggerHandler := echo.WrapHandler(httpSwagger.Handler(
		httpSwagger.InstanceName("swagger"),
		httpSwagger.URL("/swagger/doc.json"),
	))
	e.GET("/swagger/", swaggerHandler)
	e.GET("/swagger/*", swaggerHandler)
	return e
}
