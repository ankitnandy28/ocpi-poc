package emsp

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	// Use the same models import path already present
	// in your existing internal/emsp/registration.go.
	"example.com/ocpi-poc/internal/models"
)

var (
	ErrLocationNotFound = errors.New("OCPI location not found")
	ErrInvalidLocation  = errors.New("invalid OCPI location")
)

type LocationStore struct {
	mu        sync.RWMutex
	locations map[string]models.OCPILocation
}

func NewLocationStore() *LocationStore {
	return &LocationStore{
		locations: make(map[string]models.OCPILocation),
	}
}

// locationKey creates a unique key for each CPO-owned Location.
func locationKey(countryCode, partyID, locationID string) string {
	countryCode = strings.ToUpper(strings.TrimSpace(countryCode))
	partyID = strings.ToUpper(strings.TrimSpace(partyID))
	locationID = strings.TrimSpace(locationID)

	return countryCode + "\x00" + partyID + "\x00" + locationID
}

func validateLocationIdentity(
	countryCode string,
	partyID string,
	locationID string,
) error {
	if len(countryCode) != 2 {
		return fmt.Errorf("%w: country_code must contain 2 characters", ErrInvalidLocation)
	}

	if len(partyID) != 3 {
		return fmt.Errorf("%w: party_id must contain 3 characters", ErrInvalidLocation)
	}

	if locationID == "" {
		return fmt.Errorf("%w: location_id cannot be empty", ErrInvalidLocation)
	}

	return nil
}

func validateLastUpdated(value string) error {
	if value == "" {
		return fmt.Errorf("%w: last_updated is required", ErrInvalidLocation)
	}

	if _, err := time.Parse(time.RFC3339Nano, value); err != nil {
		return fmt.Errorf("%w: last_updated must be a valid RFC3339 timestamp", ErrInvalidLocation)
	}

	return nil
}

// cloneLocation prevents callers from modifying stored nested slices.
func cloneLocation(location models.OCPILocation) models.OCPILocation {
	cloned := location

	if location.EVSEs != nil {
		cloned.EVSEs = make([]models.OCPIEVSE, len(location.EVSEs))

		copy(cloned.EVSEs, location.EVSEs)

		for i := range location.EVSEs {
			if location.EVSEs[i].Connectors != nil {
				cloned.EVSEs[i].Connectors = append(
					[]models.OCPIConnector(nil),
					location.EVSEs[i].Connectors...,
				)
			}
		}
	}

	return cloned
}

// PutLocation creates or replaces a complete Location object.
func (s *LocationStore) PutLocation(location models.OCPILocation) error {
	if s == nil {
		return errors.New("location store is not initialized")
	}

	location.CountryCode = strings.ToUpper(strings.TrimSpace(location.CountryCode))
	location.PartyID = strings.ToUpper(strings.TrimSpace(location.PartyID))
	location.ID = strings.TrimSpace(location.ID)

	if err := validateLocationIdentity(
		location.CountryCode,
		location.PartyID,
		location.ID,
	); err != nil {
		return err
	}

	if err := validateLastUpdated(location.LastUpdated); err != nil {
		return err
	}

	key := locationKey(
		location.CountryCode,
		location.PartyID,
		location.ID,
	)

	s.mu.Lock()
	defer s.mu.Unlock()

	s.locations[key] = cloneLocation(location)

	return nil
}

// GetLocation retrieves a Location using its owner and Location ID.
func (s *LocationStore) GetLocation(
	countryCode string,
	partyID string,
	locationID string,
) (models.OCPILocation, bool) {
	if s == nil {
		return models.OCPILocation{}, false
	}

	key := locationKey(countryCode, partyID, locationID)

	s.mu.RLock()
	defer s.mu.RUnlock()

	location, exists := s.locations[key]
	if !exists {
		return models.OCPILocation{}, false
	}

	return cloneLocation(location), true
}

// PatchLocation merges a partial JSON update into an existing Location.
// Fields omitted from the PATCH body remain unchanged.
func (s *LocationStore) PatchLocation(
	countryCode string,
	partyID string,
	locationID string,
	patchJSON []byte,
) (models.OCPILocation, error) {
	if s == nil {
		return models.OCPILocation{}, errors.New("location store is not initialized")
	}

	countryCode = strings.ToUpper(strings.TrimSpace(countryCode))
	partyID = strings.ToUpper(strings.TrimSpace(partyID))
	locationID = strings.TrimSpace(locationID)

	if err := validateLocationIdentity(countryCode, partyID, locationID); err != nil {
		return models.OCPILocation{}, err
	}

	var patchFields map[string]json.RawMessage

	if err := json.Unmarshal(patchJSON, &patchFields); err != nil {
		return models.OCPILocation{}, fmt.Errorf(
			"%w: invalid PATCH JSON: %v",
			ErrInvalidLocation,
			err,
		)
	}

	if len(patchFields) == 0 {
		return models.OCPILocation{}, fmt.Errorf(
			"%w: PATCH body cannot be empty",
			ErrInvalidLocation,
		)
	}

	lastUpdatedRaw, exists := patchFields["last_updated"]
	if !exists {
		return models.OCPILocation{}, fmt.Errorf(
			"%w: PATCH requires last_updated",
			ErrInvalidLocation,
		)
	}

	var lastUpdated string

	if err := json.Unmarshal(lastUpdatedRaw, &lastUpdated); err != nil {
		return models.OCPILocation{}, fmt.Errorf(
			"%w: invalid last_updated",
			ErrInvalidLocation,
		)
	}

	if err := validateLastUpdated(lastUpdated); err != nil {
		return models.OCPILocation{}, err
	}

	key := locationKey(countryCode, partyID, locationID)

	s.mu.Lock()
	defer s.mu.Unlock()

	existing, exists := s.locations[key]
	if !exists {
		return models.OCPILocation{}, ErrLocationNotFound
	}

	// Convert the existing Location into a JSON object.
	existingJSON, err := json.Marshal(existing)
	if err != nil {
		return models.OCPILocation{}, fmt.Errorf("marshal existing Location: %w", err)
	}

	var mergedFields map[string]json.RawMessage

	if err := json.Unmarshal(existingJSON, &mergedFields); err != nil {
		return models.OCPILocation{}, fmt.Errorf("decode existing Location: %w", err)
	}

	// Apply only the fields supplied in the PATCH request.
	for field, value := range patchFields {
		mergedFields[field] = value
	}

	mergedJSON, err := json.Marshal(mergedFields)
	if err != nil {
		return models.OCPILocation{}, fmt.Errorf("marshal updated Location: %w", err)
	}

	var updated models.OCPILocation

	if err := json.Unmarshal(mergedJSON, &updated); err != nil {
		return models.OCPILocation{}, fmt.Errorf(
			"%w: invalid updated Location: %v",
			ErrInvalidLocation,
			err,
		)
	}

	updated.CountryCode = strings.ToUpper(strings.TrimSpace(updated.CountryCode))
	updated.PartyID = strings.ToUpper(strings.TrimSpace(updated.PartyID))

	// The URL identity must agree with the resulting object.
	if updated.CountryCode != countryCode ||
		updated.PartyID != partyID ||
		updated.ID != locationID {
		return models.OCPILocation{}, fmt.Errorf(
			"%w: Location identity cannot be changed through PATCH",
			ErrInvalidLocation,
		)
	}

	if err := validateLastUpdated(updated.LastUpdated); err != nil {
		return models.OCPILocation{}, err
	}

	s.locations[key] = cloneLocation(updated)

	return cloneLocation(updated), nil
}
