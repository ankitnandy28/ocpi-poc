package models

// OCPICredentials is the Credentials object exchanged during registration.
// URL must point to the peer's OCPI Versions endpoint.
type OCPICredentials struct {
	Token      string     `json:"token"`
	URL        string     `json:"url"`
	HubPartyID string     `json:"hub_party_id,omitempty"`
	Roles      []OCPIRole `json:"roles"`
}

// OCPICredentialsEndpointData is retained as a descriptive alias for the
// data returned by GET/POST/PUT on the Credentials endpoint.
type OCPICredentialsEndpointData = OCPICredentials

// OCPICredentialsRequest is the payload sent by a registering party.
type OCPICredentialsRequest = OCPICredentials

// OCPIRole identifies one role provided by an OCPI party.
// party_id and country_code are direct fields in the role object.
type OCPIRole struct {
	Role            string                   `json:"role"`
	BusinessDetails OCPIPartyBusinessDetails `json:"business_details"`
	PartyID         string                   `json:"party_id"`
	CountryCode     string                   `json:"country_code"`
}

// OCPICredentialsRequestRole is retained for existing registration code.
type OCPICredentialsRequestRole = OCPIRole

// OCPIPartyIdentity identifies an OCPI party.
type OCPIPartyIdentity struct {
	CountryCode string `json:"country_code"`
	PartyID     string `json:"party_id"`
}

// OCPIPartyBusinessDetails contains the human-readable party information.
type OCPIPartyBusinessDetails struct {
	Name    string     `json:"name"`
	Website string     `json:"website,omitempty"`
	Logo    *OCPIImage `json:"logo,omitempty"`
}

// OCPIImage describes a party logo.
type OCPIImage struct {
	URL       string `json:"url"`
	Thumbnail string `json:"thumbnail,omitempty"`
	Category  string `json:"category"`
	Type      string `json:"type"`
	Width     int    `json:"width,omitempty"`
	Height    int    `json:"height,omitempty"`
}

// OCPIVersion identifies one supported OCPI version.
type OCPIVersion struct {
	Version string `json:"version"`
	URL     string `json:"url"`
}

// OCPIVersionsReply is returned by GET /ocpi/versions.
type OCPIVersionsReply struct {
	Status        string        `json:"status,omitempty"`
	StatusMessage string        `json:"status_message,omitempty"`
	StatusCode    int           `json:"status_code"`
	Timestamp     string        `json:"timestamp"`
	Data          []OCPIVersion `json:"data"`
}

// OCPIEndpoint describes one module endpoint in Version Details.
type OCPIEndpoint struct {
	Identifier string `json:"identifier"`
	Role       string `json:"role,omitempty"`
	URL        string `json:"url"`
}

// OCPIVersionDetailsData is the data returned by GET /ocpi/{version}.
type OCPIVersionDetailsData struct {
	Version   string         `json:"version"`
	Endpoints []OCPIEndpoint `json:"endpoints"`
}

// OCPIVersionDetailsReply wraps Version Details.
type OCPIVersionDetailsReply struct {
	Status        string                 `json:"status,omitempty"`
	StatusMessage string                 `json:"status_message,omitempty"`
	StatusCode    int                    `json:"status_code"`
	Timestamp     string                 `json:"timestamp,omitempty"`
	Data          OCPIVersionDetailsData `json:"data"`
}

// OCPICredentialsReply wraps the Credentials endpoint response.
type OCPICredentialsReply struct {
	Status        string                      `json:"status,omitempty"`
	StatusMessage string                      `json:"status_message,omitempty"`
	StatusCode    int                         `json:"status_code"`
	Timestamp     string                      `json:"timestamp,omitempty"`
	Data          OCPICredentialsEndpointData `json:"data"`
}
