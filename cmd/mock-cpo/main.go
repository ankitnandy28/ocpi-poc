package main

import (
	"log"

	"example.com/ocpi-poc/internal/config"
	"example.com/ocpi-poc/internal/cpo"
	"example.com/ocpi-poc/internal/server"
)

func main() {
	// generating mock charging locations
	locations := cpo.BuildLocations(25)

	// starting echo
	e := server.NewCPOServer(locations)

	// getting configured cpo listening address.
	addr := config.CPOAddr()

	// next i try display server information
	log.Printf("Mock CPO running at http://localhost%s", addr)
	log.Printf("Swagger page at http://localhost%s/swagger/index.html", addr)

	// starting echo server
	if err := e.Start(addr); err != nil {
		log.Fatal(err)
	}
}
