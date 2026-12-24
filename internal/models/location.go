// models package has shared domain objects and ocpi request/response dtos.
package models

// location is charging site containing one or more EVSEs
type Location struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Address     string  `json:"address"`
	City        string  `json:"city"`
	Country     string  `json:"country"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
	EVSEs       []EVSE  `json:"evses"`
	LastUpdated string  `json:"last_updated"`
}
