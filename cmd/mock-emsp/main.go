// main package onnect mock emsp dependencies and starts its echo server
// ocpi request handling i implemented under internal/emsp and internal/server
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"example.com/ocpi-poc/internal/config"
	"example.com/ocpi-poc/internal/database"
	emspservice "example.com/ocpi-poc/internal/emsp"
	"example.com/ocpi-poc/internal/models"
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
	var repo *repository.Postgres
	var encryptionKey []byte
	var restoredRegistration bool
	var locationStore *emspservice.LocationStore
	var peerCredentialsStore *emspservice.PeerCredentialsStore
	initialState := models.EMSPKnownEndpoints{
		BaseURL:       config.CPOBaseURL(),
		BootstrapTok:  config.TokenRaw(),
		ReceiverToken: emspservice.DefaultReceiverToken,
	}

	// postgresql restore 3 independent kinds of state: received Locations, emsp outgoing registration with a cpo and incoming peer credentials
	if postgres != nil {
		defer postgres.Close()
		repo = repository.NewPostgres(postgres.Pool())
		encryptionKey, err = security.ParseKey(config.OCPIEncryptionKey())
		if err != nil {
			log.Fatalf("secure token persistence is not configured: %v", err)
		}
		loadCtx, loadCancel := context.WithTimeout(context.Background(), 30*time.Second)
		locationStore, err = emspservice.NewPersistentLocationStore(loadCtx, repo)
		if err == nil {
			peerCredentialsStore, err = emspservice.NewPersistentPeerCredentialsStore(loadCtx, repo, encryptionKey, initialState.ReceiverToken)
		}
		if err == nil {
			savedState, encryptedToken, tokenHash, found, loadErr := repo.LoadEMSPRegistration(loadCtx)
			if loadErr != nil {
				err = loadErr
			} else if found {
				var registeredToken string
				registeredToken, err = security.Decrypt(encryptionKey, encryptedToken)
				if err == nil && !security.VerifyToken(registeredToken, tokenHash) {
					err = fmt.Errorf("persisted eMSP registration token hash does not match decrypted token")
				}
				if err == nil {
					initialState = savedState
					initialState.RegisteredTok = registeredToken
					initialState.BootstrapTok = config.TokenRaw()
					initialState.ReceiverToken = emspservice.DefaultReceiverToken
					restoredRegistration = true
				}
			}
		}
		loadCancel()
		if err != nil {
			log.Fatalf("restore eMSP PostgreSQL state: %v", err)
		}
		if restoredRegistration {
			log.Printf("PostgreSQL connected; restored %d eMSP locations and existing CPO registration", locationStore.Count())
		} else {
			log.Printf("PostgreSQL connected; restored %d eMSP locations; no saved CPO registration yet", locationStore.Count())
		}
		if peerCredentialsStore.IsRegistered() {
			log.Printf("PostgreSQL connected; restored incoming peer Credentials registration")
		}
	} else {
		locationStore = emspservice.NewLocationStore()
		peerCredentialsStore = emspservice.NewPeerCredentialsStore(initialState.ReceiverToken)
		log.Printf("DATABASE_URL is not set; using the existing in-memory demo stores")
	}

	// runtimestate is live concurrency safe view used by handlers after outbound registration goroutine completes
	client := emspservice.NewClient(10 * time.Second)
	state := emspservice.NewRuntimeState(initialState)
	e := server.NewEMSPServerWithPeerCredentials(client, state, config.EMSPBaseURL(), locationStore, peerCredentialsStore)
	// starting registration only when no successful registration was restored
	// this prevents rotating cpoissued token on every process restart
	if !restoredRegistration && !config.EMSPAutoRegister() {
		log.Printf("EMSP_AUTO_REGISTER is disabled; waiting for the CPO to initiate Credentials registration")
	} else if !restoredRegistration {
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
			if repo != nil {
				ciphertext, encryptErr := security.Encrypt(encryptionKey, registered.RegisteredTok)
				if encryptErr != nil {
					log.Printf("Mock eMSP: could not encrypt registered CPO token: %v", encryptErr)
					return
				}
				persistCtx, persistCancel := context.WithTimeout(context.Background(), 10*time.Second)
				persistErr := repo.SaveEMSPRegistration(
					persistCtx,
					registered,
					ciphertext,
					security.HashToken(registered.RegisteredTok),
				)
				persistCancel()
				if persistErr != nil {
					log.Printf("Mock eMSP: registration succeeded but could not persist it: %v", persistErr)
					return
				}
			}
			state.Set(registered)
			log.Printf("Mock eMSP registered with CPO; Locations endpoint: %s", registered.LocationsURL)
		}()
	} else {
		log.Printf("Mock eMSP restored its existing CPO registration; automatic re-registration skipped")
	}
	addr := config.EMSPAddr()
	log.Printf("Mock eMSP running at http://localhost%s", addr)
	log.Printf("Swagger UI: http://localhost%s/swagger/index.html", addr)
	if err := e.Start(addr); err != nil {
		log.Fatal(err)
	}
}
