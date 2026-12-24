package emsp

import (
	"context"
	"fmt"
	"sort"
	"time"

	"example.com/ocpi-poc/internal/models"
)

// this is implemented by the postgres repository. Keeping interface in emsp package lets LocationStore remain independent of the database driver while supporting startup restoration and durable writes.
type LocationPersistence interface {
	LoadEMSPLocations(ctx context.Context) ([]models.OCPILocation, error)
	UpsertEMSPLocation(ctx context.Context, location models.OCPILocation) error
}

// restoring emsp locations from persistence and connects subsequent ocpi put/patch operations to same repository
func NewPersistentLocationStore(ctx context.Context, persistence LocationPersistence) (*LocationStore, error) {
	if persistence == nil {
		return nil, fmt.Errorf("eMSP location persistence is nil")
	}
	locations, err := persistence.LoadEMSPLocations(ctx)
	if err != nil {
		return nil, fmt.Errorf("restore eMSP locations: %w", err)
	}
	store := NewLocationStore()
	store.persistence = persistence
	for _, location := range locations {
		store.locations[locationKey(location.CountryCode, location.PartyID, location.ID)] = cloneLocation(location)
	}
	return store, nil
}

func (s *LocationStore) persist(location models.OCPILocation) error {
	if s == nil || s.persistence == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := s.persistence.UpsertEMSPLocation(ctx, cloneLocation(location)); err != nil {
		return fmt.Errorf("persist eMSP Location %s: %w", location.ID, err)
	}
	return nil
}

// returning defensive, stable snapshot of emsp's stored data
func (s *LocationStore) ListLocations() []models.OCPILocation {
	if s == nil {
		return []models.OCPILocation{}
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]models.OCPILocation, 0, len(s.locations))
	for _, location := range s.locations {
		out = append(out, cloneLocation(location))
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].CountryCode != out[j].CountryCode {
			return out[i].CountryCode < out[j].CountryCode
		}
		if out[i].PartyID != out[j].PartyID {
			return out[i].PartyID < out[j].PartyID
		}
		return out[i].ID < out[j].ID
	})
	return out
}

// count return number of Locations currently held by the emsp store.
func (s *LocationStore) Count() int {
	if s == nil {
		return 0
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.locations)
}
