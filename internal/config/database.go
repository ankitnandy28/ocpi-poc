package config

import (
	"os"
	"strings"
)

// databaseUrl returns postgresql connection url. An empty value disables postgresql bootstrap so the existing in-memory demo remains available.
func DatabaseURL() string {
	return strings.TrimSpace(os.Getenv("DATABASE_URL"))
}

// ocpiEncryptionKey gives base64-encoded aes key used to encrypt persisted ocpi tokens. It is need when database persistence is on
func OCPIEncryptionKey() string {
	return strings.TrimSpace(os.Getenv("OCPI_ENCRYPTION_KEY"))
}

// this is onboarding token the cpo uses when it initiates the reverse credentials handshake with the emsp
func EMSPBootstrapToken() string {
	return strings.TrimSpace(os.Getenv("EMSP_BOOTSTRAP_TOKEN"))
}

// this controls whether the eMSP initiates the default outbound credentials handshake with the cpo. Default is true, i set false only when explicitly showing alternative cpoinitiated handshake.
func EMSPAutoRegister() bool {
	value := strings.ToLower(strings.TrimSpace(os.Getenv("EMSP_AUTO_REGISTER")))
	return value != "false" && value != "0" && value != "no"
}

// this the alternative flow where cpo starts credentials handshake. It defaults false to stop both parties initiating duplicate handshakes at thesame time.
func CPOAutoRegister() bool {
	value := strings.ToLower(strings.TrimSpace(os.Getenv("CPO_AUTO_REGISTER")))
	return value == "true" || value == "1" || value == "yes"
}
