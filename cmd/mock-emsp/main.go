// Mock eMSP process entry point. Application routes and OCPI request logic
// are implemented in internal/emsp and internal/server.
package main

import (
	"log"
	"time"

	"example.com/ocpi-poc/internal/config"
	emspservice "example.com/ocpi-poc/internal/emsp"
	"example.com/ocpi-poc/internal/models"
	"example.com/ocpi-poc/internal/server"
)

func main() {
	client := emspservice.NewClient(10 * time.Second)
	state := emspservice.NewRuntimeState(models.EMSPKnownEndpoints{
		BaseURL:       config.CPOBaseURL(),
		BootstrapTok:  config.TokenRaw(),
		ReceiverToken: emspservice.DefaultReceiverToken,
	})

	e := server.NewEMSPServer(client, state, config.EMSPBaseURL())

	// Start the Echo server first: the CPO must be able to discover the eMSP's
	// public /ocpi/versions and Version Details endpoints during registration.
	go func() {
		time.Sleep(300 * time.Millisecond)
		registered, err := client.RegisterWithRetry(
			config.CPOBaseURL(),
			config.TokenRaw(),
			config.EMSPBaseURL(),
			5,
			2*time.Second,
		)
		if err != nil {
			log.Printf("Mock eMSP: automatic OCPI registration failed: %v", err)
			return
		}
		state.Set(registered)
		log.Printf("Mock eMSP registered with CPO; Locations endpoint: %s", registered.LocationsURL)
	}()

	addr := config.EMSPAddr()
	log.Printf("Mock eMSP running at http://localhost%s", addr)
	log.Printf("Swagger UI: http://localhost%s/swagger/index.html", addr)
	if err := e.Start(addr); err != nil {
		log.Fatal(err)
	}
}
