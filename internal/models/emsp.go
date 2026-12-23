package models

// OCPILocationsReply is the OCPI response returned when retrieving locations.
type OCPILocationsReply struct {
	StatusCode    int              `json:"status_code"`
	StatusMessage string           `json:"status_message"`
	Data          []map[string]any `json:"data"`
	Timestamp     string           `json:"timestamp"`
}

// EMSPReply is the local summary returned by the Mock eMSP API.
type EMSPReply struct {
	ReceivedFrom  string             `json:"received_from"`
	LocationCount int                `json:"location_count"`
	LocationIDs   []string           `json:"location_ids"`
	OCPIReply     OCPILocationsReply `json:"ocpi_reply"`
}

// EMSPKnownEndpoints contains values discovered during registration.
type EMSPKnownEndpoints struct {
	BaseURL       string `json:"base_url,omitempty"`
	BootstrapTok  string `json:"-"`
	ReceiverToken string `json:"-"`
	RegisteredTok string `json:"-"`
	LocationsURL  string `json:"locations_url,omitempty"`
}
