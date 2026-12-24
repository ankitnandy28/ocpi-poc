package emsp

import (
	"encoding/json"
	"fmt"
	"strings"

	"example.com/ocpi-poc/internal/models"
)

// finding an evse inside the specified Location.
func (s *LocationStore) GetEVSE(
	countryCode string,
	partyID string,
	locationID string,
	evseUID string,
) (models.OCPIEVSE, bool) {
	if s == nil {
		return models.OCPIEVSE{}, false
	}

	key := locationKey(countryCode, partyID, locationID)
	evseUID = strings.TrimSpace(evseUID)
	s.mu.RLock()
	defer s.mu.RUnlock()
	location, exists := s.locations[key]
	if !exists {
		return models.OCPIEVSE{}, false
	}
	for _, evse := range location.EVSEs {
		if evse.UID == evseUID {
			return cloneEVSE(evse), true
		}
	}
	return models.OCPIEVSE{}, false
}

// creating evse or replaces the matching uid inside an existing location.
// the returned bool is true only when a new EVSE was inserted
func (s *LocationStore) PutEVSE(
	countryCode string,
	partyID string,
	locationID string,
	evse models.OCPIEVSE,
) (bool, error) {
	if s == nil {
		return false, fmt.Errorf("location store is not initialized")
	}
	countryCode = strings.ToUpper(strings.TrimSpace(countryCode))
	partyID = strings.ToUpper(strings.TrimSpace(partyID))
	locationID = strings.TrimSpace(locationID)
	evse.UID = strings.TrimSpace(evse.UID)
	if err := validateLocationIdentity(countryCode, partyID, locationID); err != nil {
		return false, err
	}
	if evse.UID == "" {
		return false, fmt.Errorf("%w: EVSE uid cannot be empty", ErrInvalidLocation)
	}
	if err := validateLastUpdated(evse.LastUpdated); err != nil {
		return false, err
	}
	key := locationKey(countryCode, partyID, locationID)
	s.mu.Lock()
	defer s.mu.Unlock()
	location, exists := s.locations[key]
	if !exists {
		return false, ErrLocationNotFound
	}
	location = cloneLocation(location)
	for i := range location.EVSEs {
		if location.EVSEs[i].UID == evse.UID {
			// Replace the EVSE with the same UID rather than creating a duplicate.
			location.EVSEs[i] = cloneEVSE(evse)

			// Propagate the child timestamp to the parent Location.
			location.LastUpdated = evse.LastUpdated
			if err := s.persist(location); err != nil {
				return false, err
			}
			s.locations[key] = location
			return false, nil
		}
	}

	// No matching UID exists, so append a new EVSE to the Location.
	location.EVSEs = append(location.EVSEs, cloneEVSE(evse))
	// Keep the parent Location's last_updated value at least as recent as this EVSE.
	location.LastUpdated = evse.LastUpdated
	if err := s.persist(location); err != nil {
		return false, err
	}
	s.locations[key] = location
	return true, nil
}

// PatchEVSE applies only the fields supplied in the JSON Merge Patch body.
// Fields omitted from the patch retain their current values.
func (s *LocationStore) PatchEVSE(
	countryCode string,
	partyID string,
	locationID string,
	evseUID string,
	patchJSON []byte,
) (models.OCPIEVSE, error) {
	if s == nil {
		return models.OCPIEVSE{}, fmt.Errorf("location store is not initialized")
	}
	countryCode = strings.ToUpper(strings.TrimSpace(countryCode))
	partyID = strings.ToUpper(strings.TrimSpace(partyID))
	locationID = strings.TrimSpace(locationID)
	evseUID = strings.TrimSpace(evseUID)
	if err := validateLocationIdentity(countryCode, partyID, locationID); err != nil {
		return models.OCPIEVSE{}, err
	}
	if evseUID == "" {
		return models.OCPIEVSE{}, fmt.Errorf(
			"%w: EVSE uid cannot be empty",
			ErrInvalidLocation,
		)
	}

	// Reject an empty PATCH and require last_updated before applying any changes.
	var patchFields map[string]json.RawMessage
	if err := json.Unmarshal(patchJSON, &patchFields); err != nil {
		return models.OCPIEVSE{}, fmt.Errorf(
			"%w: invalid EVSE PATCH JSON: %v",
			ErrInvalidLocation,
			err,
		)
	}

	if len(patchFields) == 0 {
		return models.OCPIEVSE{}, fmt.Errorf(
			"%w: EVSE PATCH body cannot be empty",
			ErrInvalidLocation,
		)
	}

	lastUpdatedRaw, exists := patchFields["last_updated"]
	if !exists {
		return models.OCPIEVSE{}, fmt.Errorf(
			"%w: EVSE PATCH requires last_updated",
			ErrInvalidLocation,
		)
	}
	var lastUpdated string
	if err := json.Unmarshal(lastUpdatedRaw, &lastUpdated); err != nil {
		return models.OCPIEVSE{}, fmt.Errorf(
			"%w: invalid EVSE last_updated",
			ErrInvalidLocation,
		)
	}
	if err := validateLastUpdated(lastUpdated); err != nil {
		return models.OCPIEVSE{}, err
	}
	key := locationKey(countryCode, partyID, locationID)
	s.mu.Lock()
	defer s.mu.Unlock()
	location, exists := s.locations[key]
	if !exists {
		return models.OCPIEVSE{}, ErrLocationNotFound
	}
	location = cloneLocation(location)
	for i := range location.EVSEs {
		if location.EVSEs[i].UID != evseUID {
			continue
		}
		current := location.EVSEs[i]
		// merge only fields present in Patch body, removed fields keep their values
		currentJSON, err := json.Marshal(current)
		if err != nil {
			return models.OCPIEVSE{}, fmt.Errorf(
				"marshal existing EVSE: %w",
				err,
			)
		}
		var mergedFields map[string]json.RawMessage
		if err := json.Unmarshal(currentJSON, &mergedFields); err != nil {
			return models.OCPIEVSE{}, fmt.Errorf(
				"decode existing EVSE: %w",
				err,
			)
		}
		for field, value := range patchFields {
			mergedFields[field] = value
		}
		mergedJSON, err := json.Marshal(mergedFields)
		if err != nil {
			return models.OCPIEVSE{}, fmt.Errorf(
				"marshal updated EVSE: %w",
				err,
			)
		}
		var updated models.OCPIEVSE
		if err := json.Unmarshal(mergedJSON, &updated); err != nil {
			return models.OCPIEVSE{}, fmt.Errorf(
				"%w: invalid updated EVSE: %v",
				ErrInvalidLocation,
				err,
			)
		}
		// evse uid is part of the resource identity and cannot be changed through Patch.
		if updated.UID != evseUID {
			return models.OCPIEVSE{}, fmt.Errorf(
				"%w: EVSE uid cannot be changed through PATCH",
				ErrInvalidLocation,
			)
		}
		if err := validateLastUpdated(updated.LastUpdated); err != nil {
			return models.OCPIEVSE{}, err
		}

		location.EVSEs[i] = cloneEVSE(updated)
		// keeping parent Location timestamp aligned with updated evse timestamp
		location.LastUpdated = updated.LastUpdated
		if err := s.persist(location); err != nil {
			return models.OCPIEVSE{}, err
		}
		s.locations[key] = location
		return cloneEVSE(updated), nil
	}
	return models.OCPIEVSE{}, fmt.Errorf(
		"%w: EVSE %q",
		ErrLocationNotFound,
		evseUID,
	)
}

// copying connector slice so callers cannot mutate stored data
func cloneEVSE(evse models.OCPIEVSE) models.OCPIEVSE {
	cloned := evse
	if evse.Connectors != nil {
		cloned.Connectors = append(
			[]models.OCPIConnector(nil),
			evse.Connectors...,
		)
	}
	return cloned
}
