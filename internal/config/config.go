// config package gives shared configuration for the two ocpi apps
package config

import (
	"encoding/base64"
	"os"
)

// default values make the two applications runnable on one development machine. 
// i replace the demo token and party identity before exposing either server externally
const (
	DefaultHost        = "localhost"
	DefaultCPOPort     = "8081"
	DefaultEMSPPort    = "8083"
	DefaultTokenRaw    = "emsp secret token 123"
	DefaultCountryCode = "IN"
	DefaultPartyID     = "DEM"
)

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

// baseUrl joins a host and port into the Http base url shownduring ocpi discovery
func BaseURL(host, port string) string {
	return "http://" + host + ":" + port
}

// tokenrawr will output configured onboarding token before ocpi base64 encoding.
func TokenRaw() string { return env("OCPI_TOKEN", DefaultTokenRaw) }

// tokenencoded func gives tokenRaw in the base64 representation used by ocpi authorization headers.
func TokenEncoded() string {
	return base64.StdEncoding.EncodeToString([]byte(TokenRaw()))
}

// below func formats the configured bootstrap token as an ocpi Token authorization value.
func AuthHeader() string { return "Token " + TokenEncoded() }

// below func is the externally shown base url of the Mock Cpo
func CPOBaseURL() string {
	return BaseURL(env("CPO_HOST", DefaultHost), env("CPO_PORT", DefaultCPOPort))
}

// this is base URL of the mock EmsP.
func EMSPBaseURL() string {
	return BaseURL(env("EMSP_HOST", DefaultHost), env("EMSP_PORT", DefaultEMSPPort))
}

// CPOAddr is listen address passed to echo, example 8081
func CPOAddr() string { return ":" + env("CPO_PORT", DefaultCPOPort) }

// EMSPAddr is local listen address passed to echo for example, 8083
func EMSPAddr() string { return ":" + env("EMSP_PORT", DefaultEMSPPort) }

// this sees cpo party's two-letter country code. It is read once at startup
var CountryCode = env("OCPI_COUNTRY_CODE", DefaultCountryCode)

// partyid sees cpo party within that country. It is read once at startup
var PartyID = env("OCPI_PARTY_ID", DefaultPartyID)
