package models

// evse represents an Electric Vehicle Supply Equipment unit.
// An evse can contain multiple physical connectors.
type EVSE struct {
	UID         string      `json:"uid"`
	Status      string      `json:"status"`
	Connectors  []Connector `json:"connectors"`
	LastUpdated string      `json:"last_updated"`
}
