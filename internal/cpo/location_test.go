package cpo

import (
	"testing"
	"time"
)

func TestBuildLocations(t *testing.T) {
	locations := BuildLocations(25)

	if len(locations) != 25 {
		t.Fatalf("expected 25 locations, got %d", len(locations))
	}

	first := locations[0]

	if first.ID != "LOC01" {
		t.Errorf("expected LOC01, got %s", first.ID)
	}

	if first.Name != "Koramangala Fast Charge Hub" {
		t.Errorf("unexpected first location name: %s", first.Name)
	}

	if len(first.EVSEs) != 2 {
		t.Fatalf("expected 2 EVSEs, got %d", len(first.EVSEs))
	}

	if first.EVSEs[0].Status != "AVAILABLE" {
		t.Errorf("expected AVAILABLE status, got %s", first.EVSEs[0].Status)
	}

	if first.EVSEs[1].Status != "CHARGING" {
		t.Errorf("expected CHARGING status, got %s", first.EVSEs[1].Status)
	}

	for _, evse := range first.EVSEs {
		if len(evse.Connectors) != 1 {
			t.Errorf("expected one connector per EVSE, got %d", len(evse.Connectors))
		}
	}

	expectedTime := "2025-01-01T00:00:00Z"

	if first.LastUpdated != expectedTime {
		t.Errorf("expected timestamp %s, got %s", expectedTime, first.LastUpdated)
	}

	last := locations[24]

	if last.ID != "LOC25" {
		t.Errorf("expected LOC25, got %s", last.ID)
	}

	if last.Name != "Bhartiya City Nikoo Homes" {
		t.Errorf("unexpected last location name: %s", last.Name)
	}

	if _, err := time.Parse(time.RFC3339, last.LastUpdated); err != nil {
		t.Errorf("invalid timestamp: %v", err)
	}
}

func TestBuildLocationsBeyondPredefinedNames(t *testing.T) {
	locations := BuildLocations(26)

	if len(locations) != 26 {
		t.Fatalf("expected 26 locations, got %d", len(locations))
	}

	if locations[25].Name != "Site 26" {
		t.Errorf("expected Site 26, got %s", locations[25].Name)
	}
}
