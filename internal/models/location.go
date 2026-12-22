package models

// location represents a charging station site containing one or more evsess.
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
