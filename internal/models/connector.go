package models

// connector represent a physical charging connector available on an evse.
type Connector struct {
	ID          string  `json:"id"`
	Standard    string  `json:"standard"`
	Format      string  `json:"format"`
	PowerType   string  `json:"power_type"`
	MaxVoltage  int     `json:"max_voltage"`
	MaxAmperage int     `json:"max_amperage"`
	MaxKW       float64 `json:"max_kw"`
	LastUpdated string  `json:"last_updated"`
}
