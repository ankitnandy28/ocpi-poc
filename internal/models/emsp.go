package models

// ocpi response returned when getting locations
type OCPILocationsReply struct {
	StatusCode    int              `json:"status_code"`
	StatusMessage string           `json:"status_message"`
	Data          []map[string]any `json:"data"`
	Timestamp     string           `json:"timestamp"`
}

// local summary returned by the mock emsp api
type EMSPReply struct {
	ReceivedFrom  string             `json:"received_from"`
	LocationCount int                `json:"location_count"`
	LocationIDs   []string           `json:"location_ids"`
	OCPIReply     OCPILocationsReply `json:"ocpi_reply"`
}

// below struct contain cpo urls and tokens discovered during registration. Token fields are runtime state, andstoring their ciphertext separately
type EMSPKnownEndpoints struct {
	BaseURL        string          `json:"base_url,omitempty"`
	BootstrapTok   string          `json:"-"`
	ReceiverToken  string          `json:"-"`
	RegisteredTok  string          `json:"-"`
	LocationsURL   string          `json:"locations_url,omitempty"`
	CPOCredentials OCPICredentials `json:"-"`
}
