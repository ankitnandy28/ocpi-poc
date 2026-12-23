package models

// for standard ospi response envelope
type OCPIResponse struct {
	StatusCode    int    `json:"status_code"`
	StatusMessage string `json:"status_message,omitempty"`
	Timestamp     string `json:"timestamp"`
	Data          any    `json:"data,omitempty"`
}

// for geographical coordinates, transmiting latitud longitude in string form.
type OCPICoordinates struct {
	Latitude  string `json:"latitude"`
	Longitude string `json:"longitude"`
}

// a charging location received from a cpo through locations module
type OCPILocation struct {
	CountryCode string          `json:"country_code"`
	PartyID     string          `json:"party_id"`
	ID          string          `json:"id"`
	Publish     bool            `json:"publish"`
	Name        string          `json:"name"`
	Address     string          `json:"address"`
	City        string          `json:"city"`
	Country     string          `json:"country"`
	Coordinates OCPICoordinates `json:"coordinates"`
	TimeZone    string          `json:"time_zone"`
	EVSEs       []OCPIEVSE      `json:"evses,omitempty"`
	LastUpdated string          `json:"last_updated"`
}

// an evse belonging to ocpi location
type OCPIEVSE struct {
	UID         string          `json:"uid"`
	Status      string          `json:"status"`
	Connectors  []OCPIConnector `json:"connectors"`
	LastUpdated string          `json:"last_updated"`
}

// a connector belonging to one evse.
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
