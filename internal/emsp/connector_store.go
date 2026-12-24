package emsp

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"example.com/ocpi-poc/internal/models"
)

// sentinel errors let receiver handlers map storage failures to ocpi status codes
var (
	ErrEVSENotFound      = errors.New("OCPI EVSE not found")
	ErrConnectorNotFound = errors.New("OCPI connector not found")
)

// below func finds connector under the specified Location and evse
func (s *LocationStore) GetConnector(
	countryCode string,
	partyID string,
	locationID string,
	evseUID string,
	connectorID string,
) (models.OCPIConnector, bool) {
	if s == nil {
		return models.OCPIConnector{}, false
	}
	key := locationKey(countryCode, partyID, locationID)
	evseUID = strings.TrimSpace(evseUID)
	connectorID = strings.TrimSpace(connectorID)
	s.mu.RLock()
	defer s.mu.RUnlock()
	location, exists := s.locations[key]
	if !exists {
		return models.OCPIConnector{}, false
	}
	for _, evse := range location.EVSEs {
		if evse.UID != evseUID {
			continue
		}
		for _, connector := range evse.Connectors {
			if connector.ID == connectorID {
				return connector, true
			}
		}
		return models.OCPIConnector{}, false
	}
	return models.OCPIConnector{}, false
}

// creating a connector or replaces the matching connector id. The returned bool is true only when a new connector was inserted.
func (s *LocationStore) PutConnector(
	countryCode string,
	partyID string,
	locationID string,
	evseUID string,
	connector models.OCPIConnector,
) (bool, error) {
	if s == nil {
		return false, errors.New("location store is not initialized")
	}
	countryCode = strings.ToUpper(strings.TrimSpace(countryCode))
	partyID = strings.ToUpper(strings.TrimSpace(partyID))
	locationID = strings.TrimSpace(locationID)
	evseUID = strings.TrimSpace(evseUID)
	connector.ID = strings.TrimSpace(connector.ID)
	if err := validateLocationIdentity(countryCode, partyID, locationID); err != nil {
		return false, err
	}
	if evseUID == "" {
		return false, fmt.Errorf(
			"%w: EVSE UID cannot be empty",
			ErrInvalidLocation,
		)
	}
	if connector.ID == "" {
		return false, fmt.Errorf(
			"%w: Connector ID cannot be empty",
			ErrInvalidLocation,
		)
	}
	if err := validateLastUpdated(connector.LastUpdated); err != nil {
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
		if location.EVSEs[i].UID != evseUID {
			continue
		}
		evse := &location.EVSEs[i]
		for j := range evse.Connectors {
			if evse.Connectors[j].ID != connector.ID {
				continue
			}
			// replacing existing connector.
			evse.Connectors[j] = connector
			// propagating last_updated to evse and location containing this connector.
			evse.LastUpdated = connector.LastUpdated
			location.LastUpdated = connector.LastUpdated
			if err := s.persist(location); err != nil {
				return false, err
			}
			s.locations[key] = location
			return false, nil
		}

		// no connector with this id exists, so append a new child to evse
		evse.Connectors = append(evse.Connectors, connector)
		evse.LastUpdated = connector.LastUpdated
		location.LastUpdated = connector.LastUpdated
		if err := s.persist(location); err != nil {
			return false, err
		}
		s.locations[key] = location
		return true, nil
	}

	return false, ErrEVSENotFound
}

// this applies only fields supplied in the json merge patch body. Fields omitted from patch retain their current values.
func (s *LocationStore) PatchConnector(
	countryCode string,
	partyID string,
	locationID string,
	evseUID string,
	connectorID string,
	patchJSON []byte,
) (models.OCPIConnector, error) {
	if s == nil {
		return models.OCPIConnector{}, errors.New("location store is not initialized")
	}
	countryCode = strings.ToUpper(strings.TrimSpace(countryCode))
	partyID = strings.ToUpper(strings.TrimSpace(partyID))
	locationID = strings.TrimSpace(locationID)
	evseUID = strings.TrimSpace(evseUID)
	connectorID = strings.TrimSpace(connectorID)
	if err := validateLocationIdentity(countryCode, partyID, locationID); err != nil {
		return models.OCPIConnector{}, err
	}
	if evseUID == "" || connectorID == "" {
		return models.OCPIConnector{}, fmt.Errorf(
			"%w: EVSE UID and Connector ID are required",
			ErrInvalidLocation,
		)
	}
	var patchFields map[string]json.RawMessage
	if err := json.Unmarshal(patchJSON, &patchFields); err != nil {
		return models.OCPIConnector{}, fmt.Errorf(
			"%w: invalid Connector PATCH JSON: %v",
			ErrInvalidLocation,
			err,
		)
	}
	if len(patchFields) == 0 {
		return models.OCPIConnector{}, fmt.Errorf(
			"%w: Connector PATCH body cannot be empty",
			ErrInvalidLocation,
		)
	}

	// ocpi nwws last_updated in every Patch request
	lastUpdatedRaw, exists := patchFields["last_updated"]
	if !exists {
		return models.OCPIConnector{}, fmt.Errorf(
			"%w: Connector PATCH requires last_updated",
			ErrInvalidLocation,
		)
	}
	var lastUpdated string
	if err := json.Unmarshal(lastUpdatedRaw, &lastUpdated); err != nil {
		return models.OCPIConnector{}, fmt.Errorf(
			"%w: invalid Connector last_updated",
			ErrInvalidLocation,
		)
	}
	if err := validateLastUpdated(lastUpdated); err != nil {
		return models.OCPIConnector{}, err
	}
	key := locationKey(countryCode, partyID, locationID)
	s.mu.Lock()
	defer s.mu.Unlock()
	location, exists := s.locations[key]
	if !exists {
		return models.OCPIConnector{}, ErrLocationNotFound
	}
	location = cloneLocation(location)
	for i := range location.EVSEs {
		evse := &location.EVSEs[i]
		if evse.UID != evseUID {
			continue
		}
		for j := range evse.Connectors {
			current := evse.Connectors[j]
			if current.ID != connectorID {
				continue
			}
			// serialize current object so incoming patch merges cleanly without zeroing out removed fields
			currentJSON, err := json.Marshal(current)
			if err != nil {
				return models.OCPIConnector{}, fmt.Errorf(
					"marshal existing Connector: %w",
					err,
				)
			}
			var mergedFields map[string]json.RawMessage

			if err := json.Unmarshal(currentJSON, &mergedFields); err != nil {
				return models.OCPIConnector{}, fmt.Errorf(
					"decode existing Connector: %w",
					err,
				)
			}
			// appling only supplied fields, removed fields remain unchanged
			for field, value := range patchFields {
				mergedFields[field] = value
			}
			mergedJSON, err := json.Marshal(mergedFields)
			if err != nil {
				return models.OCPIConnector{}, fmt.Errorf(
					"marshal updated Connector: %w",
					err,
				)
			}
			var updated models.OCPIConnector
			if err := json.Unmarshal(mergedJSON, &updated); err != nil {
				return models.OCPIConnector{}, fmt.Errorf(
					"%w: invalid updated Connector: %v",
					ErrInvalidLocation,
					err,
				)
			}
			// connector id is object identity and must not be replaced by a Patch
			if updated.ID != connectorID {
				return models.OCPIConnector{}, fmt.Errorf(
					"%w: Connector ID cannot be changed through PATCH",
					ErrInvalidLocation,
				)
			}
			if err := validateLastUpdated(updated.LastUpdated); err != nil {
				return models.OCPIConnector{}, err
			}
			// continuing merged connector before publishing it in in memory map
			evse.Connectors[j] = updated
			// a child update changes containing evse and Location snapshots too
			evse.LastUpdated = updated.LastUpdated
			location.LastUpdated = updated.LastUpdated
			if err := s.persist(location); err != nil {
				return models.OCPIConnector{}, err
			}
			s.locations[key] = location
			return updated, nil
		}
		return models.OCPIConnector{}, fmt.Errorf(
			"%w: Connector %q",
			ErrConnectorNotFound,
			connectorID,
		)
	}
	return models.OCPIConnector{}, fmt.Errorf(
		"%w: EVSE %q",
		ErrEVSENotFound,
		evseUID,
	)
}
