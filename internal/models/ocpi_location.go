package models

// OCPIResponse is the standard OCPI response envelope.
type OCPIResponse struct {
	StatusCode    int    `json:"status_code"`
	StatusMessage string `json:"status_message,omitempty"`
	Timestamp     string `json:"timestamp"`
	Data          any    `json:"data,omitempty"`
}

// OCPICoordinates carries geographical coordinates as strings, as required by OCPI.
type OCPICoordinates struct {
	Latitude  string `json:"latitude"`
	Longitude string `json:"longitude"`
}

// OCPILocation is the OCPI representation of a charging location.
type OCPILocation struct {
	CountryCode string          `json:"country_code"`
	PartyID     string          `json:"party_id"`
	ID          string          `json:"id"`
	Publish     bool            `json:"publish"`
	Name        string          `json:"name,omitempty"`
	Address     string          `json:"address"`
	City        string          `json:"city"`
	Country     string          `json:"country"`
	Coordinates OCPICoordinates `json:"coordinates"`
	TimeZone    string          `json:"time_zone"`
	EVSEs       []OCPIEVSE      `json:"evses,omitempty"`
	LastUpdated string          `json:"last_updated"`
}

// OCPIEVSE is an OCPI EVSE contained in a location.
type OCPIEVSE struct {
	UID         string          `json:"uid"`
	Status      string          `json:"status"`
	Connectors  []OCPIConnector `json:"connectors"`
	LastUpdated string          `json:"last_updated"`
}

// OCPIConnector describes one connector.
type OCPIConnector struct {
	ID               string `json:"id"`
	Standard         string `json:"standard"`
	Format           string `json:"format"`
	PowerType        string `json:"power_type"`
	MaxVoltage       int    `json:"max_voltage"`
	MaxAmperage      int    `json:"max_amperage"`
	MaxElectricPower int    `json:"max_electric_power,omitempty"`
	LastUpdated      string `json:"last_updated"`
}
