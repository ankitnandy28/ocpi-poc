// Package config provides shared configuration for the two OCPI demo apps.
package config

import (
	"encoding/base64"
	"os"
)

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

func BaseURL(host, port string) string {
	return "http://" + host + ":" + port
}

func TokenRaw() string { return env("OCPI_TOKEN", DefaultTokenRaw) }

func TokenEncoded() string {
	return base64.StdEncoding.EncodeToString([]byte(TokenRaw()))
}

func AuthHeader() string { return "Token " + TokenEncoded() }

func CPOBaseURL() string {
	return BaseURL(env("CPO_HOST", DefaultHost), env("CPO_PORT", DefaultCPOPort))
}

func EMSPBaseURL() string {
	return BaseURL(env("EMSP_HOST", DefaultHost), env("EMSP_PORT", DefaultEMSPPort))
}

func CPOAddr() string  { return ":" + env("CPO_PORT", DefaultCPOPort) }
func EMSPAddr() string { return ":" + env("EMSP_PORT", DefaultEMSPPort) }

var CountryCode = env("OCPI_COUNTRY_CODE", DefaultCountryCode)
var PartyID = env("OCPI_PARTY_ID", DefaultPartyID)
