package models

// OCPICredentials is the Credentials object exchanged during registration. Url is pointing to peer's ocpi Versions endpoint.
type OCPICredentials struct {
	Token      string     `json:"token"`
	URL        string     `json:"url"`
	HubPartyID string     `json:"hub_party_id,omitempty"`
	Roles      []OCPIRole `json:"roles"`
}

// this below is alias for data returned by GET/POST/PUT on the credentials endpoint
type OCPICredentialsEndpointData = OCPICredentials

// this is payload sent by registering party
type OCPICredentialsRequest = OCPICredentials

// below struct sees one role provided by an ocpi party
// party_id and country_code are direct fields in role object
type OCPIRole struct {
	Role            string                   `json:"role"`
	BusinessDetails OCPIPartyBusinessDetails `json:"business_details"`
	PartyID         string                   `json:"party_id"`
	CountryCode     string                   `json:"country_code"`
}

// for existing registration code.
type OCPICredentialsRequestRole = OCPIRole

// this struct will identify a ocpi party
type OCPIPartyIdentity struct {
	CountryCode string `json:"country_code"`
	PartyID     string `json:"party_id"`
}

// this struct has humanreadable party information
type OCPIPartyBusinessDetails struct {
	Name    string     `json:"name"`
	Website string     `json:"website,omitempty"`
	Logo    *OCPIImage `json:"logo,omitempty"`
}

// this describe party logo
type OCPIImage struct {
	URL       string `json:"url"`
	Thumbnail string `json:"thumbnail,omitempty"`
	Category  string `json:"category"`
	Type      string `json:"type"`
	Width     int    `json:"width,omitempty"`
	Height    int    `json:"height,omitempty"`
}

// this struct is identify 1 supported ocpi version.
type OCPIVersion struct {
	Version string `json:"version"`
	URL     string `json:"url"`
}

// this struct is returned by GET /ocpi/versions.
type OCPIVersionsReply struct {
	Status        string        `json:"status,omitempty"`
	StatusMessage string        `json:"status_message,omitempty"`
	StatusCode    int           `json:"status_code"`
	Timestamp     string        `json:"timestamp"`
	Data          []OCPIVersion `json:"data"`
}

// this explain 1 module endpoint in Version Details
type OCPIEndpoint struct {
	Identifier string `json:"identifier"`
	Role       string `json:"role,omitempty"`
	URL        string `json:"url"`
}

// this is data returned by GET /ocpi/{version}
type OCPIVersionDetailsData struct {
	Version   string         `json:"version"`
	Endpoints []OCPIEndpoint `json:"endpoints"`
}

// this wraps Version details.
type OCPIVersionDetailsReply struct {
	Status        string                 `json:"status,omitempty"`
	StatusMessage string                 `json:"status_message,omitempty"`
	StatusCode    int                    `json:"status_code"`
	Timestamp     string                 `json:"timestamp,omitempty"`
	Data          OCPIVersionDetailsData `json:"data"`
}

// this struct wraps credentials endpoint response
type OCPICredentialsReply struct {
	Status        string                      `json:"status,omitempty"`
	StatusMessage string                      `json:"status_message,omitempty"`
	StatusCode    int                         `json:"status_code"`
	Timestamp     string                      `json:"timestamp,omitempty"`
	Data          OCPICredentialsEndpointData `json:"data"`
}
