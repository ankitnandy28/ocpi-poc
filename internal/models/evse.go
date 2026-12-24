package models

// evse can expose multiple physical Connectors
type EVSE struct {
	UID         string      `json:"uid"`
	Status      string      `json:"status"`
	Connectors  []Connector `json:"connectors"`
	LastUpdated string      `json:"last_updated"`
}
