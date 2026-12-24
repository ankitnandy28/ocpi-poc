// package main connets mock cpo dependencies and starts its echo server
package main

import (
	"context"
	"log"
	"time"

	"example.com/ocpi-poc/internal/config"
	"example.com/ocpi-poc/internal/cpo"
	"example.com/ocpi-poc/internal/credentials"
	"example.com/ocpi-poc/internal/database"
	"example.com/ocpi-poc/internal/repository"
	"example.com/ocpi-poc/internal/security"
	"example.com/ocpi-poc/internal/server"
)

func main() {
	startupCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	postgres, err := database.OpenConfigured(startupCtx, config.DatabaseURL())
	cancel()
	if err != nil {
		log.Fatalf("PostgreSQL startup failed: %v", err)
	}
	// generate demo seed data. When postgresql enabled, it is inserted only into an empty cpo table, later restarts load persisted records
	locations := cpo.BuildLocations(25)
	tokenStore := credentials.NewTokenStore()
	senderStore := cpo.NewPeerRegistrationStore()
	var repo *repository.Postgres
	var encryptionKey []byte
	if postgres != nil {
		defer postgres.Close()
		repo = repository.NewPostgres(postgres.Pool())
		var keyErr error
		encryptionKey, keyErr = security.ParseKey(config.OCPIEncryptionKey())
		if keyErr != nil {
			log.Fatalf("secure token persistence is not configured: %v", keyErr)
		}
		seedCtx, seedCancel := context.WithTimeout(context.Background(), 30*time.Second)
		locations, err = repo.EnsureCPOLocations(seedCtx, locations, config.CountryCode, config.PartyID)
		if err == nil {
			tokenStore, err = credentials.NewPersistentTokenStore(seedCtx, repo, encryptionKey)
		}
		if err == nil {
			senderStore, err = cpo.NewPersistentPeerRegistrationStore(seedCtx, repo, encryptionKey)
		}
		seedCancel()
		if err != nil {
			log.Fatalf("restore CPO PostgreSQL state: %v", err)
		}
		if tokenStore.IsRegistered() {
			log.Printf("PostgreSQL connected; loaded %d CPO locations and restored peer Credentials", len(locations))
		} else {
			log.Printf("PostgreSQL connected; loaded %d CPO locations; no registered inbound peer yet", len(locations))
		}
		if senderStore.IsRegistered() {
			log.Printf("PostgreSQL connected; restored CPO-initiated eMSP registration")
		}
	} else {
		log.Printf("DATABASE_URL is not set; using the existing in-memory demo stores")
	}
	// build echo only after stores have been restored, so handlers see the same persisted registration state that startup just loaded
	e := server.NewCPOServerWithPeerRegistration(locations, tokenStore, senderStore)

	// echo listens on all interfaces at the configured port; CPOBaseURL is separately used for the public url advertised to ocpi peers
	addr := config.CPOAddr()
	// printing local addresses used during development
	log.Printf("Mock CPO running at http://localhost%s", addr)
	log.Printf("Swagger page at http://localhost%s/swagger/index.html", addr)

	// optionally starting reverse cpo to emsp credentials handshake. This i enable only when out of hand emsp bootstrap token configured
	if config.CPOAutoRegister() {
		if tokenStore.IsRegistered() {
			log.Printf("Existing eMSP-initiated Credentials registration already exchanges tokens in both directions; separate CPO-initiated registration is not needed")
		} else if senderStore.IsRegistered() {
			log.Printf("Restored CPO-to-eMSP sender registration; automatic registration skipped")
		} else if bootstrap := config.EMSPBootstrapToken(); bootstrap == "" {
			log.Printf("CPO_AUTO_REGISTER is enabled but EMSP_BOOTSTRAP_TOKEN is empty; reverse registration skipped")
		} else {
			bootstrap := config.EMSPBootstrapToken()
			go func() {
				time.Sleep(500 * time.Millisecond)
				ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
				defer cancel()
				sender := cpo.NewCredentialsSender(senderStore, 10*time.Second)
				if err := sender.RegisterWithRetry(ctx, config.EMSPBaseURL(), bootstrap, config.CPOBaseURL(), 10, 2*time.Second); err != nil {
					log.Printf("Mock CPO: automatic registration with eMSP failed: %v", err)
					return
				}
				log.Printf("Mock CPO registered with eMSP; reverse Credentials handshake completed")
			}()
		}
	}
	// next i starting server after optional registration been scheduled
	if err := e.Start(addr); err != nil {
		log.Fatal(err)
	}
}
