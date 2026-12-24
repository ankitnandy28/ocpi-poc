// Package cpo creates the CPO demo dataset and manages CPO-initiated peer registration.
package cpo

import (
	"fmt"
	"time"

	"example.com/ocpi-poc/internal/models"
)

// BuildLocations creates deterministic sample charging sites for the Mock CPO.
// Each site contains two EVSEs with representative AC and DC connectors. The
// first 25 names are predefined Bengaluru-area examples; additional records use
// numbered site names so pagination can be demonstrated with larger datasets.
func BuildLocations(n int) []models.Location {
	names := []string{
		"Koramangala Fast Charge Hub",
		"Whitefield Tech Park Charger",
		"Hebbal Flyover Hub",
		"Yelahanka New Town",
		"Indiranagar 100 Feet Road",
		"Jayanagar 4th Block",
		"Electronic City Phase 1",
		"Marathahalli Bridge",
		"Banashankari 2nd Stage",
		"Rajajinagar Metro",
		"Malleshwaram 8th Cross",
		"Yeshwanthpur Junction",
		"Bellandur Lake View",
		"Sarjapur Road Hub",
		"HSR Layout Sector 2",
		"BTM Layout 2nd Stage",
		"JP Nagar 6th Phase",
		"Basavanagudi Circle",
		"Domlur Flyover",
		"Ulsoor Lake Side",
		"Hennur Main Road",
		"Bommanahalli Industrial",
		"Kengeri Satellite Town",
		"Devanahalli Airport Road",
		"Bhartiya City Nikoo Homes",
	}

	out := make([]models.Location, 0, n)

	base := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)

	for i := 0; i < n; i++ {
		updatedAt := base.Add(time.Duration(i) * 12 * time.Hour).
			Format(time.RFC3339)

		name := fmt.Sprintf("Site %02d", i+1)

		if i < len(names) {
			name = names[i]
		}

		out = append(out, models.Location{
			ID:      fmt.Sprintf("LOC%02d", i+1),
			Name:    name,
			Address: fmt.Sprintf("%d Demo Street", 10+i),
			City:    "Bengaluru",
			Country: "IND",

			Latitude:  12.900000 + float64(i)*0.01,
			Longitude: 77.500000 + float64(i)*0.01,

			EVSEs: []models.EVSE{
				{
					UID:         fmt.Sprintf("EVSE-%03d-A", i+1),
					Status:      "AVAILABLE",
					LastUpdated: updatedAt,

					Connectors: []models.Connector{
						{
							ID:          "1",
							Standard:    "IEC_62196_T2",
							Format:      "SOCKET",
							PowerType:   "AC_3_PHASE",
							MaxVoltage:  230,
							MaxAmperage: 32,
							MaxKW:       22,
							LastUpdated: updatedAt,
						},
					},
				},
				{
					UID:         fmt.Sprintf("EVSE-%03d-B", i+1),
					Status:      "CHARGING",
					LastUpdated: updatedAt,

					Connectors: []models.Connector{
						{
							ID:          "1",
							Standard:    "IEC_62196_T2_COMBO",
							Format:      "CABLE",
							PowerType:   "DC",
							MaxVoltage:  500,
							MaxAmperage: 120,
							MaxKW:       60,
							LastUpdated: updatedAt,
						},
					},
				},
			},

			LastUpdated: updatedAt,
		})
	}

	return out
}
