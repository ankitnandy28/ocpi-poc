package models

// this is standard ocpi response envelope.
type OCPIResponse struct {
	StatusCode    int    `json:"status_code"`
	StatusMessage string `json:"status_message,omitempty"`
	Timestamp     string `json:"timestamp"`
	Data          any    `json:"data,omitempty"`
}

// this struct carry latitude and longitude as strings in ocpi payload
type OCPICoordinates struct {
	Latitude  string `json:"latitude"`
	Longitude string `json:"longitude"`
}

// this is ocpi representation of a charging location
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

// this below is a ocpi evse stored in a location
type OCPIEVSE struct {
	UID         string          `json:"uid"`
	Status      string          `json:"status"`
	Connectors  []OCPIConnector `json:"connectors"`
	LastUpdated string          `json:"last_updated"`
}

// below struct is for one physical connector, electric power expressing in watts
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

// this is typed ocpi envelope for a paginated Locations response
type OCPILocationsResponse struct {
	StatusCode    int            `json:"status_code"`
	StatusMessage string         `json:"status_message,omitempty"`
	Timestamp     string         `json:"timestamp"`
	Data          []OCPILocation `json:"data"`
}

// this is the typed ocpienvelope for one Location.
type OCPILocationResponse struct {
	StatusCode    int          `json:"status_code"`
	StatusMessage string       `json:"status_message,omitempty"`
	Timestamp     string       `json:"timestamp"`
	Data          OCPILocation `json:"data"`
}

// this is typed ocpi envelope for 1 evse.
type OCPIEVSEResponse struct {
	StatusCode    int      `json:"status_code"`
	StatusMessage string   `json:"status_message,omitempty"`
	Timestamp     string   `json:"timestamp"`
	Data          OCPIEVSE `json:"data"`
}

// this struct is typed ocpi envelope for 1 connector
type OCPIConnectorResponse struct {
	StatusCode    int           `json:"status_code"`
	StatusMessage string        `json:"status_message,omitempty"`
	Timestamp     string        `json:"timestamp"`
	Data          OCPIConnector `json:"data"`
}
