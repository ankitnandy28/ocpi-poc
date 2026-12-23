package models

import "encoding/json"

// ocpi response received when retrieving charging locations
type OCPILocationsReply struct {
	StatusCode    int              `json:"status_code"`
	StatusMessage string           `json:"status_message"`
	Data          []map[string]any `json:"data"`
	Timestamp     string           `json:"timestamp"`
}

// response returned by the Mock emsp application to its api caller.
type EMSPReply struct {
	ReceivedFrom  string             `json:"received_from"`
	LocationCount int                `json:"location_count"`
	LocationIDs   []string           `json:"location_ids"`
	OCPIReply     OCPILocationsReply `json:"ocpi_reply"`
}

// showing standard ocpi response returned by GET /ocpi/versions.
type OCPIVersionsReply struct {
	Status        string        `json:"status,omitempty"`
	StatusMessage string        `json:"status_message,omitempty"`
	StatusCode    int           `json:"status_code"`
	Timestamp     string        `json:"timestamp"`
	Data          []OCPIVersion `json:"data"`
}

// one supported ocpi version
type OCPIVersion struct {
	Version string `json:"version"`
	URL     string `json:"url"`
}

// response containing available ocpi modules like credentials and locations.
type OCPIModuleListReply struct {
	StatusCode int               `json:"status_code"`
	Status     string            `json:"status_message,omitempty"`
	Timestamp  string            `json:"timestamp,omitempty"`
	Data       []json.RawMessage `json:"data"`
}

// the data section returned by ocpi credentials endpoint
type OCPICredentialsEndpointData struct {
	Token       string         `json:"token"`
	URL         string         `json:"url"`
	Roles       []OCPIRole     `json:"roles"`
	Endpoints   []OCPIEndpoint `json:"endpoints"`
	CountryCode string         `json:"country_code"`
	PartyID     string         `json:"party_id"`
}

// showing a role returned during ocpi credentials registration
type OCPIRole struct {
	Role            string                   `json:"role"`
	BusinessDetails OCPIPartyBusinessDetails `json:"business_details,omitempty"`
	Party           OCPIPartyIdentity        `json:"party"`
	Token           string                   `json:"token,omitempty"`
	Endpoints       []OCPIEndpoint           `json:"endpoints"`
}

// holding endpoint configuration for a ocpi module.
type OCPIEndpoint struct {
	Identifier string `json:"identifier"`
	Role       string `json:"role,omitempty"`
	URL        string `json:"url"`
}

// i show ocpi party identity
type OCPIPartyIdentity struct {
	CountryCode string `json:"country_code"`
	PartyID     string `json:"party_id"`
}

// to show response received from GET, POST or PUT on credentials endpoint
type OCPICredentialsReply struct {
	Status     string                      `json:"status"`
	StatusCode int                         `json:"status_code"`
	Data       OCPICredentialsEndpointData `json:"data"`
}

// store info discovered during version discovery, credentials registration
type EMSPKnownEndpoints struct {
	BaseURL      string
	BootstrapTok string

	// recivertoken is TOKEN_B, created by emsp.
	// cpo uses it when sending requests to emsp
	ReceiverToken string `json:"-"`

	// registeredTok is TOKEN_C, issued by cpo
	// msp uses it when requesting data from cpo
	RegisteredTok string

	LocationsURL string
}

// this below will describe ocpi modules supported by specific protocol version
type OCPIVersionDetailsData struct {
	Version   string         `json:"version"`
	Endpoints []OCPIEndpoint `json:"endpoints"`
}

// showing version details response returned by ocpi version endpoint.
type OCPIVersionDetailsReply struct {
	Status        string                 `json:"status,omitempty"`
	StatusMessage string                 `json:"status_message,omitempty"`
	StatusCode    int                    `json:"status_code"`
	Timestamp     string                 `json:"timestamp,omitempty"`
	Data          OCPIVersionDetailsData `json:"data"`
}

// me assuming this human understandable business information for ocpi party
type OCPIPartyBusinessDetails struct {
	Name    string `json:"name"`
	Website string `json:"website,omitempty"`
}

// request body sent during ocpi credentials post or Put registration
type OCPICredentialsRequest struct {
	Token string                       `json:"token"`
	URL   string                       `json:"url"`
	Roles []OCPICredentialsRequestRole `json:"roles"`
}

// this is one party role declared during credentials registration
type OCPICredentialsRequestRole struct {
	Role            string                   `json:"role"`
	BusinessDetails OCPIPartyBusinessDetails `json:"business_details"`
	Party           OCPIPartyIdentity        `json:"party"`
	Endpoints       []OCPIEndpoint           `json:"endpoints"`
}
