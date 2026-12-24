// Package repository contains PostgreSQL persistence for OCPI charging data and Credentials state.
package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"example.com/ocpi-poc/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// postgres persists cpo source data and emsp-received ocpi data
type Postgres struct {
	pool *pgxpool.Pool
}

// this func makes a repository backed by shared pgx connection pool
func NewPostgres(pool *pgxpool.Pool) *Postgres {
	return &Postgres{pool: pool}
}

func (r *Postgres) ready() error {
	if r == nil || r.pool == nil {
		return fmt.Errorf("PostgreSQL repository is not initialized")
	}
	return nil
}

// EnsureCPOLocations func below seeds database only when cpo has no stored locations.
// subsequent restarts load persisted records instead of replacing them with freshly made mock data
func (r *Postgres) EnsureCPOLocations(ctx context.Context, seed []models.Location, countryCode, partyID string) ([]models.Location, error) {
	if err := r.ready(); err != nil {
		return nil, err
	}
	countryCode = strings.ToUpper(strings.TrimSpace(countryCode))
	partyID = strings.ToUpper(strings.TrimSpace(partyID))
	var count int
	if err := r.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM cpo_locations WHERE country_code=$1 AND party_id=$2`,
		countryCode, partyID,
	).Scan(&count); err != nil {
		return nil, fmt.Errorf("count persisted CPO locations: %w", err)
	}
	if count == 0 {
		for _, location := range seed {
			if err := r.UpsertCPOLocation(ctx, countryCode, partyID, location); err != nil {
				return nil, fmt.Errorf("seed CPO location %q: %w", location.ID, err)
			}
		}
	}
	return r.LoadCPOLocations(ctx, countryCode, partyID)
}

// this func reads running cpo location objects in stable order
func (r *Postgres) LoadCPOLocations(ctx context.Context, countryCode, partyID string) ([]models.Location, error) {
	if err := r.ready(); err != nil {
		return nil, err
	}
	rows, err := r.pool.Query(ctx,
		`SELECT payload FROM cpo_locations WHERE country_code=$1 AND party_id=$2 ORDER BY location_id`,
		strings.ToUpper(strings.TrimSpace(countryCode)),
		strings.ToUpper(strings.TrimSpace(partyID)),
	)
	if err != nil {
		return nil, fmt.Errorf("query CPO locations: %w", err)
	}
	defer rows.Close()
	locations := make([]models.Location, 0)
	for rows.Next() {
		var payload []byte
		var location models.Location
		if err := rows.Scan(&payload); err != nil {
			return nil, fmt.Errorf("read CPO location payload: %w", err)
		}
		if err := json.Unmarshal(payload, &location); err != nil {
			return nil, fmt.Errorf("decode CPO location payload: %w", err)
		}
		locations = append(locations, location)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate CPO locations: %w", err)
	}
	return locations, nil
}

// UpsertCPOLocation func below writing a cpo Location and its Evse/Connector children in a single transaction. The payload json holding complete application dto.
func (r *Postgres) UpsertCPOLocation(ctx context.Context, countryCode, partyID string, location models.Location) error {
	if err := r.ready(); err != nil {
		return err
	}
	countryCode = strings.ToUpper(strings.TrimSpace(countryCode))
	partyID = strings.ToUpper(strings.TrimSpace(partyID))
	if len(countryCode) != 2 || len(partyID) != 3 || strings.TrimSpace(location.ID) == "" {
		return fmt.Errorf("invalid CPO Location identity")
	}
	updatedAt, err := parseTimestamp(location.LastUpdated)
	if err != nil {
		return fmt.Errorf("CPO Location %q last_updated: %w", location.ID, err)
	}
	payload, err := json.Marshal(location)
	if err != nil {
		return fmt.Errorf("marshal CPO Location %q: %w", location.ID, err)
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin CPO Location transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(context.Background()) }()
	if _, err := tx.Exec(ctx, `
		INSERT INTO cpo_locations (country_code, party_id, location_id, last_updated, payload)
		VALUES ($1,$2,$3,$4,$5::jsonb)
		ON CONFLICT (country_code, party_id, location_id) DO UPDATE
		SET last_updated=EXCLUDED.last_updated, payload=EXCLUDED.payload, updated_at=NOW()`,
		countryCode, partyID, location.ID, updatedAt, string(payload)); err != nil {
		return fmt.Errorf("upsert CPO Location %q: %w", location.ID, err)
	}
	// Replacing child rows from the full Location snapshot. Cascading foreign keys remove connectors attached to deleted evses
	if _, err := tx.Exec(ctx, `DELETE FROM cpo_evses WHERE country_code=$1 AND party_id=$2 AND location_id=$3`, countryCode, partyID, location.ID); err != nil {
		return fmt.Errorf("replace CPO EVSE rows: %w", err)
	}
	for _, evse := range location.EVSEs {
		evseUpdated, err := parseTimestamp(evse.LastUpdated)
		if err != nil {
			return fmt.Errorf("CPO EVSE %q last_updated: %w", evse.UID, err)
		}
		evsePayload, err := json.Marshal(evse)
		if err != nil {
			return fmt.Errorf("marshal CPO EVSE %q: %w", evse.UID, err)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO cpo_evses (country_code, party_id, location_id, evse_uid, last_updated, payload)
			VALUES ($1,$2,$3,$4,$5,$6::jsonb)`,
			countryCode, partyID, location.ID, evse.UID, evseUpdated, string(evsePayload)); err != nil {
			return fmt.Errorf("insert CPO EVSE %q: %w", evse.UID, err)
		}
		for _, connector := range evse.Connectors {
			connectorUpdated, err := parseTimestamp(connector.LastUpdated)
			if err != nil {
				return fmt.Errorf("CPO Connector %q last_updated: %w", connector.ID, err)
			}
			connectorPayload, err := json.Marshal(connector)
			if err != nil {
				return fmt.Errorf("marshal CPO Connector %q: %w", connector.ID, err)
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO cpo_connectors (country_code, party_id, location_id, evse_uid, connector_id, last_updated, payload)
				VALUES ($1,$2,$3,$4,$5,$6,$7::jsonb)`,
				countryCode, partyID, location.ID, evse.UID, connector.ID, connectorUpdated, string(connectorPayload)); err != nil {
				return fmt.Errorf("insert CPO Connector %q: %w", connector.ID, err)
			}
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit CPO Location transaction: %w", err)
	}
	return nil
}

// restoring all Location objects received by the emsp
func (r *Postgres) LoadEMSPLocations(ctx context.Context) ([]models.OCPILocation, error) {
	if err := r.ready(); err != nil {
		return nil, err
	}
	rows, err := r.pool.Query(ctx, `SELECT payload FROM emsp_locations ORDER BY country_code, party_id, location_id`)
	if err != nil {
		return nil, fmt.Errorf("query eMSP locations: %w", err)
	}
	defer rows.Close()
	locations := make([]models.OCPILocation, 0)
	for rows.Next() {
		var payload []byte
		var location models.OCPILocation
		if err := rows.Scan(&payload); err != nil {
			return nil, fmt.Errorf("read eMSP location payload: %w", err)
		}
		if err := json.Unmarshal(payload, &location); err != nil {
			return nil, fmt.Errorf("decode eMSP location payload: %w", err)
		}
		locations = append(locations, location)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate eMSP locations: %w", err)
	}
	return locations, nil
}

// this func storing a received location and its nested EVSE/Connector objects transactionally so partial writes cannot leave orphan child rows
func (r *Postgres) UpsertEMSPLocation(ctx context.Context, location models.OCPILocation) error {
	if err := r.ready(); err != nil {
		return err
	}
	countryCode := strings.ToUpper(strings.TrimSpace(location.CountryCode))
	partyID := strings.ToUpper(strings.TrimSpace(location.PartyID))
	location.ID = strings.TrimSpace(location.ID)
	if len(countryCode) != 2 || len(partyID) != 3 || location.ID == "" {
		return fmt.Errorf("invalid eMSP Location identity")
	}
	updatedAt, err := parseTimestamp(location.LastUpdated)
	if err != nil {
		return fmt.Errorf("eMSP Location %q last_updated: %w", location.ID, err)
	}
	payload, err := json.Marshal(location)
	if err != nil {
		return fmt.Errorf("marshal eMSP Location %q: %w", location.ID, err)
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin eMSP Location transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(context.Background()) }()
	if _, err := tx.Exec(ctx, `
		INSERT INTO emsp_locations (country_code, party_id, location_id, last_updated, payload)
		VALUES ($1,$2,$3,$4,$5::jsonb)
		ON CONFLICT (country_code, party_id, location_id) DO UPDATE
		SET last_updated=EXCLUDED.last_updated, payload=EXCLUDED.payload, received_at=NOW()`,
		countryCode, partyID, location.ID, updatedAt, string(payload)); err != nil {
		return fmt.Errorf("upsert eMSP Location %q: %w", location.ID, err)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM emsp_evses WHERE country_code=$1 AND party_id=$2 AND location_id=$3`, countryCode, partyID, location.ID); err != nil {
		return fmt.Errorf("replace eMSP EVSE rows: %w", err)
	}
	for _, evse := range location.EVSEs {
		evseUpdated, err := parseTimestamp(evse.LastUpdated)
		if err != nil {
			return fmt.Errorf("eMSP EVSE %q last_updated: %w", evse.UID, err)
		}
		evsePayload, err := json.Marshal(evse)
		if err != nil {
			return fmt.Errorf("marshal eMSP EVSE %q: %w", evse.UID, err)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO emsp_evses (country_code, party_id, location_id, evse_uid, last_updated, payload)
			VALUES ($1,$2,$3,$4,$5,$6::jsonb)`, countryCode, partyID, location.ID, evse.UID, evseUpdated, string(evsePayload)); err != nil {
			return fmt.Errorf("insert eMSP EVSE %q: %w", evse.UID, err)
		}
		for _, connector := range evse.Connectors {
			connectorUpdated, err := parseTimestamp(connector.LastUpdated)
			if err != nil {
				return fmt.Errorf("eMSP Connector %q last_updated: %w", connector.ID, err)
			}
			connectorPayload, err := json.Marshal(connector)
			if err != nil {
				return fmt.Errorf("marshal eMSP Connector %q: %w", connector.ID, err)
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO emsp_connectors (country_code, party_id, location_id, evse_uid, connector_id, last_updated, payload)
				VALUES ($1,$2,$3,$4,$5,$6,$7::jsonb)`,
				countryCode, partyID, location.ID, evse.UID, connector.ID, connectorUpdated, string(connectorPayload)); err != nil {
				return fmt.Errorf("insert eMSP Connector %q: %w", connector.ID, err)
			}
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit eMSP Location transaction: %w", err)
	}
	return nil
}

// parseTimestamp func is accepting timestamp layouts written by demo seed data and ocpi payloads before storing them in postgres timestamp columns
func parseTimestamp(value string) (time.Time, error) {
	parsed, err := time.Parse(time.RFC3339Nano, strings.TrimSpace(value))
	if err != nil {
		return time.Time{}, fmt.Errorf("must be a valid RFC3339 timestamp: %w", err)
	}
	return parsed, nil
}

// LoadCPOTokenState func is restoring registered peer's public credentials fields, the encrypted token supplied by that peer, and the hash of the token issued by this cpo.
// the peer token itself is deliberately not stored in jsonb.
func (r *Postgres) LoadCPOTokenState(ctx context.Context) (models.OCPICredentials, []byte, []byte, []byte, bool, error) {
	if err := r.ready(); err != nil {
		return models.OCPICredentials{}, nil, nil, nil, false, err
	}
	var credentialsJSON, encryptedPeerToken, encryptedIssuedToken, issuedTokenHash []byte
	err := r.pool.QueryRow(ctx, `
		SELECT peer_credentials, peer_token_ciphertext, issued_token_ciphertext, issued_token_hash
		FROM cpo_peer_credentials WHERE singleton_id=1`).Scan(
		&credentialsJSON, &encryptedPeerToken, &encryptedIssuedToken, &issuedTokenHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.OCPICredentials{}, nil, nil, nil, false, nil
	}
	if err != nil {
		return models.OCPICredentials{}, nil, nil, nil, false, fmt.Errorf("load persisted CPO peer Credentials: %w", err)
	}
	var peer models.OCPICredentials
	if err := json.Unmarshal(credentialsJSON, &peer); err != nil {
		return models.OCPICredentials{}, nil, nil, nil, false, fmt.Errorf("decode persisted CPO peer Credentials: %w", err)
	}
	if len(encryptedPeerToken) == 0 || len(issuedTokenHash) != 32 {
		return models.OCPICredentials{}, nil, nil, nil, false, fmt.Errorf("persisted CPO token state is incomplete")
	}
	return peer, encryptedPeerToken, encryptedIssuedToken, issuedTokenHash, true, nil
}

// Replacing the singleton cpo peer registration. Both tokens encrypted by the caller, issued token hash is kept for authentication checks without depending on decrypting token
func (r *Postgres) SaveCPOTokenState(ctx context.Context, peer models.OCPICredentials, encryptedPeerToken, encryptedIssuedToken, issuedTokenHash []byte) error {
	if err := r.ready(); err != nil {
		return err
	}
	if len(peer.Roles) == 0 || len(encryptedPeerToken) == 0 || len(encryptedIssuedToken) == 0 || len(issuedTokenHash) != 32 {
		return fmt.Errorf("CPO peer Credentials and encrypted peer/issued token state are required")
	}
	countryCode := strings.ToUpper(strings.TrimSpace(peer.Roles[0].CountryCode))
	partyID := strings.ToUpper(strings.TrimSpace(peer.Roles[0].PartyID))
	if len(countryCode) != 2 || len(partyID) != 3 {
		return fmt.Errorf("invalid persisted CPO peer party identity")
	}
	peer.Token = ""
	credentialsJSON, err := json.Marshal(peer)
	if err != nil {
		return fmt.Errorf("marshal CPO peer Credentials: %w", err)
	}
	_, err = r.pool.Exec(ctx, `
		INSERT INTO cpo_peer_credentials
			(singleton_id, peer_country_code, peer_party_id, peer_credentials,
			 peer_token_ciphertext, issued_token_ciphertext, issued_token_hash, updated_at)
		VALUES (1,$1,$2,$3::jsonb,$4,$5,$6,NOW())
		ON CONFLICT (singleton_id) DO UPDATE SET
			peer_country_code=EXCLUDED.peer_country_code,
			peer_party_id=EXCLUDED.peer_party_id,
			peer_credentials=EXCLUDED.peer_credentials,
			peer_token_ciphertext=EXCLUDED.peer_token_ciphertext,
			issued_token_ciphertext=EXCLUDED.issued_token_ciphertext,
			issued_token_hash=EXCLUDED.issued_token_hash,
			updated_at=NOW()`, countryCode, partyID, string(credentialsJSON), encryptedPeerToken, encryptedIssuedToken, issuedTokenHash)
	if err != nil {
		return fmt.Errorf("save CPO peer Credentials: %w", err)
	}
	return nil
}

// below func removing ongoing cpo peer registration
func (r *Postgres) DeleteCPOTokenState(ctx context.Context) error {
	if err := r.ready(); err != nil {
		return err
	}
	if _, err := r.pool.Exec(ctx, `DELETE FROM cpo_peer_credentials WHERE singleton_id=1`); err != nil {
		return fmt.Errorf("delete persisted CPO peer Credentials: %w", err)
	}
	return nil
}

// restoring the cpo endpoint metadata and encrypted registered token used by the emsp. Token plaintext is never read from jsonb.
func (r *Postgres) LoadEMSPRegistration(ctx context.Context) (models.EMSPKnownEndpoints, []byte, []byte, bool, error) {
	if err := r.ready(); err != nil {
		return models.EMSPKnownEndpoints{}, nil, nil, false, err
	}
	var baseURL, locationsURL string
	var credentialsJSON, encryptedToken, tokenHash []byte
	err := r.pool.QueryRow(ctx, `
		SELECT cpo_base_url, locations_url, cpo_credentials,
		       cpo_token_ciphertext, cpo_token_hash
		FROM emsp_registration WHERE singleton_id=1`).Scan(
		&baseURL, &locationsURL, &credentialsJSON, &encryptedToken, &tokenHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.EMSPKnownEndpoints{}, nil, nil, false, nil
	}
	if err != nil {
		return models.EMSPKnownEndpoints{}, nil, nil, false, fmt.Errorf("load persisted eMSP registration: %w", err)
	}
	var cpoCredentials models.OCPICredentials
	if err := json.Unmarshal(credentialsJSON, &cpoCredentials); err != nil {
		return models.EMSPKnownEndpoints{}, nil, nil, false, fmt.Errorf("decode persisted CPO Credentials: %w", err)
	}
	if len(encryptedToken) == 0 || len(tokenHash) != 32 {
		return models.EMSPKnownEndpoints{}, nil, nil, false, fmt.Errorf("persisted eMSP registration token state is incomplete")
	}
	return models.EMSPKnownEndpoints{
		BaseURL:        baseURL,
		LocationsURL:   locationsURL,
		CPOCredentials: cpoCredentials,
	}, encryptedToken, tokenHash, true, nil
}

// continuing a successful credentials handshake. The registered token is encrypted at rest, a hash kept for integrity checks.
func (r *Postgres) SaveEMSPRegistration(ctx context.Context, state models.EMSPKnownEndpoints, encryptedToken, tokenHash []byte) error {
	if err := r.ready(); err != nil {
		return err
	}
	if strings.TrimSpace(state.BaseURL) == "" || strings.TrimSpace(state.LocationsURL) == "" ||
		len(encryptedToken) == 0 || len(tokenHash) != 32 {
		return fmt.Errorf("eMSP registration endpoints and encrypted token state are required")
	}
	cpoCredentials := state.CPOCredentials
	cpoCredentials.Token = ""
	credentialsJSON, err := json.Marshal(cpoCredentials)
	if err != nil {
		return fmt.Errorf("marshal CPO Credentials for eMSP registration: %w", err)
	}
	_, err = r.pool.Exec(ctx, `
		INSERT INTO emsp_registration
			(singleton_id, cpo_base_url, locations_url, cpo_credentials,
			 cpo_token_ciphertext, cpo_token_hash, updated_at)
		VALUES (1,$1,$2,$3::jsonb,$4,$5,NOW())
		ON CONFLICT (singleton_id) DO UPDATE SET
			cpo_base_url=EXCLUDED.cpo_base_url,
			locations_url=EXCLUDED.locations_url,
			cpo_credentials=EXCLUDED.cpo_credentials,
			cpo_token_ciphertext=EXCLUDED.cpo_token_ciphertext,
			cpo_token_hash=EXCLUDED.cpo_token_hash,
			updated_at=NOW()`, strings.TrimRight(state.BaseURL, "/"), strings.TrimRight(state.LocationsURL, "/"),
		string(credentialsJSON), encryptedToken, tokenHash)
	if err != nil {
		return fmt.Errorf("save eMSP registration: %w", err)
	}
	return nil
}

// removing continuing emsp registration state
func (r *Postgres) DeleteEMSPRegistration(ctx context.Context) error {
	if err := r.ready(); err != nil {
		return err
	}
	if _, err := r.pool.Exec(ctx, `DELETE FROM emsp_registration WHERE singleton_id=1`); err != nil {
		return fmt.Errorf("delete persisted eMSP registration: %w", err)
	}
	return nil
}

// restoring a peer registered with the emsp's symmetric Credentials receiver. Token values never stored inside the jsonb record.
func (r *Postgres) LoadEMSPPeerCredentials(ctx context.Context) (models.OCPICredentials, []byte, []byte, []byte, []byte, bool, error) {
	if err := r.ready(); err != nil {
		return models.OCPICredentials{}, nil, nil, nil, nil, false, err
	}
	var credentialsJSON, encryptedPeerToken, peerTokenHash, encryptedIssuedToken, issuedTokenHash []byte
	err := r.pool.QueryRow(ctx, `
		SELECT peer_credentials, peer_token_ciphertext, peer_token_hash,
		       issued_token_ciphertext, issued_token_hash
		FROM emsp_peer_credentials WHERE singleton_id=1`).Scan(
		&credentialsJSON, &encryptedPeerToken, &peerTokenHash, &encryptedIssuedToken, &issuedTokenHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.OCPICredentials{}, nil, nil, nil, nil, false, nil
	}
	if err != nil {
		return models.OCPICredentials{}, nil, nil, nil, nil, false, fmt.Errorf("load eMSP peer Credentials: %w", err)
	}
	var peer models.OCPICredentials
	if err := json.Unmarshal(credentialsJSON, &peer); err != nil {
		return models.OCPICredentials{}, nil, nil, nil, nil, false, fmt.Errorf("decode eMSP peer Credentials: %w", err)
	}
	if len(encryptedPeerToken) == 0 || len(encryptedIssuedToken) == 0 || len(peerTokenHash) != 32 || len(issuedTokenHash) != 32 {
		return models.OCPICredentials{}, nil, nil, nil, nil, false, fmt.Errorf("persisted eMSP peer Credentials token state is incomplete")
	}
	return peer, encryptedPeerToken, peerTokenHash, encryptedIssuedToken, issuedTokenHash, true, nil
}

// replacing the singleton peer registration received by the emsp. Both token values must already be encrypted by caller.
func (r *Postgres) SaveEMSPPeerCredentials(ctx context.Context, peer models.OCPICredentials, encryptedPeerToken, peerTokenHash, encryptedIssuedToken, issuedTokenHash []byte) error {
	if err := r.ready(); err != nil {
		return err
	}
	if len(peer.Roles) == 0 || len(encryptedPeerToken) == 0 || len(encryptedIssuedToken) == 0 || len(peerTokenHash) != 32 || len(issuedTokenHash) != 32 {
		return fmt.Errorf("eMSP peer Credentials and encrypted token state are required")
	}
	countryCode := strings.ToUpper(strings.TrimSpace(peer.Roles[0].CountryCode))
	partyID := strings.ToUpper(strings.TrimSpace(peer.Roles[0].PartyID))
	if len(countryCode) != 2 || len(partyID) != 3 {
		return fmt.Errorf("invalid persisted eMSP peer party identity")
	}
	peer.Token = ""
	credentialsJSON, err := json.Marshal(peer)
	if err != nil {
		return fmt.Errorf("marshal eMSP peer Credentials: %w", err)
	}
	_, err = r.pool.Exec(ctx, `
		INSERT INTO emsp_peer_credentials
			(singleton_id, peer_country_code, peer_party_id, peer_credentials,
			 peer_token_ciphertext, peer_token_hash, issued_token_ciphertext,
			 issued_token_hash, updated_at)
		VALUES (1,$1,$2,$3::jsonb,$4,$5,$6,$7,NOW())
		ON CONFLICT (singleton_id) DO UPDATE SET
			peer_country_code=EXCLUDED.peer_country_code,
			peer_party_id=EXCLUDED.peer_party_id,
			peer_credentials=EXCLUDED.peer_credentials,
			peer_token_ciphertext=EXCLUDED.peer_token_ciphertext,
			peer_token_hash=EXCLUDED.peer_token_hash,
			issued_token_ciphertext=EXCLUDED.issued_token_ciphertext,
			issued_token_hash=EXCLUDED.issued_token_hash,
			updated_at=NOW()`, countryCode, partyID, string(credentialsJSON), encryptedPeerToken, peerTokenHash, encryptedIssuedToken, issuedTokenHash)
	if err != nil {
		return fmt.Errorf("save eMSP peer Credentials: %w", err)
	}
	return nil
}

// this func removing symmetric credentials peer record
func (r *Postgres) DeleteEMSPPeerCredentials(ctx context.Context) error {
	if err := r.ready(); err != nil {
		return err
	}
	if _, err := r.pool.Exec(ctx, `DELETE FROM emsp_peer_credentials WHERE singleton_id=1`); err != nil {
		return fmt.Errorf("delete eMSP peer Credentials: %w", err)
	}
	return nil
}

// restoring cpo initated registration with a emsp. The cpo sent token and emspissued token are encrypted separately
func (r *Postgres) LoadCPOSenderRegistration(ctx context.Context) (models.OCPICredentials, []byte, []byte, []byte, []byte, []byte, []byte, bool, bool, error) {
	if err := r.ready(); err != nil {
		return models.OCPICredentials{}, nil, nil, nil, nil, nil, nil, false, false, err
	}
	var credentialsJSON, sentCiphertext, sentHash, peerCiphertext, peerHash, pendingCiphertext, pendingHash []byte
	var registered bool
	err := r.pool.QueryRow(ctx, `
		SELECT emsp_credentials, sent_token_ciphertext, sent_token_hash,
		       peer_token_ciphertext, peer_token_hash, pending_sent_token_ciphertext,
		       pending_sent_token_hash, is_registered
		FROM cpo_emsp_registration WHERE singleton_id=1`).Scan(
		&credentialsJSON, &sentCiphertext, &sentHash, &peerCiphertext, &peerHash,
		&pendingCiphertext, &pendingHash, &registered)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.OCPICredentials{}, nil, nil, nil, nil, nil, nil, false, false, nil
	}
	if err != nil {
		return models.OCPICredentials{}, nil, nil, nil, nil, nil, nil, false, false, fmt.Errorf("load CPO-to-eMSP registration: %w", err)
	}
	var peer models.OCPICredentials
	if err := json.Unmarshal(credentialsJSON, &peer); err != nil {
		return models.OCPICredentials{}, nil, nil, nil, nil, nil, nil, false, false, fmt.Errorf("decode CPO-to-eMSP Credentials: %w", err)
	}
	if len(sentCiphertext) == 0 || len(sentHash) != 32 {
		return models.OCPICredentials{}, nil, nil, nil, nil, nil, nil, false, false, fmt.Errorf("persisted CPO sender token state is incomplete")
	}
	if registered && (len(peerCiphertext) == 0 || len(peerHash) != 32) {
		return models.OCPICredentials{}, nil, nil, nil, nil, nil, nil, false, false, fmt.Errorf("persisted eMSP-issued token state is incomplete")
	}
	if (len(pendingCiphertext) == 0) != (len(pendingHash) == 0) || (len(pendingHash) > 0 && len(pendingHash) != 32) {
		return models.OCPICredentials{}, nil, nil, nil, nil, nil, nil, false, false, fmt.Errorf("persisted pending CPO token rotation is incomplete")
	}
	return peer, sentCiphertext, sentHash, peerCiphertext, peerHash, pendingCiphertext, pendingHash, registered, true, nil
}

// continuing cpo token before the eMSP validates the cpo's endpoints during Post registration.
func (r *Postgres) SaveCPOSenderPending(ctx context.Context, peer models.OCPICredentials, sentTokenCiphertext, sentTokenHash []byte) error {
	if err := r.ready(); err != nil {
		return err
	}
	if strings.TrimSpace(peer.URL) == "" || len(sentTokenCiphertext) == 0 || len(sentTokenHash) != 32 {
		return fmt.Errorf("eMSP Versions URL and encrypted CPO sender token are required")
	}
	peer.Token = ""
	credentialsJSON, err := json.Marshal(peer)
	if err != nil {
		return fmt.Errorf("marshal pending eMSP Credentials: %w", err)
	}
	_, err = r.pool.Exec(ctx, `
		INSERT INTO cpo_emsp_registration
			(singleton_id, emsp_credentials, sent_token_ciphertext, sent_token_hash,
			 peer_token_ciphertext, peer_token_hash, is_registered, updated_at)
		VALUES (1,$1::jsonb,$2,$3,NULL,NULL,FALSE,NOW())
		ON CONFLICT (singleton_id) DO UPDATE SET
			emsp_credentials=EXCLUDED.emsp_credentials,
			sent_token_ciphertext=EXCLUDED.sent_token_ciphertext,
			sent_token_hash=EXCLUDED.sent_token_hash,
			peer_token_ciphertext=NULL,
			peer_token_hash=NULL,
			pending_sent_token_ciphertext=NULL,
			pending_sent_token_hash=NULL,
			is_registered=FALSE,
			updated_at=NOW()`, string(credentialsJSON), sentTokenCiphertext, sentTokenHash)
	if err != nil {
		return fmt.Errorf("save pending CPO-to-eMSP registration: %w", err)
	}
	return nil
}

// saving the emsp's response token and peer data.
func (r *Postgres) CompleteCPOSenderRegistration(ctx context.Context, peer models.OCPICredentials, peerTokenCiphertext, peerTokenHash []byte) error {
	if err := r.ready(); err != nil {
		return err
	}
	if strings.TrimSpace(peer.URL) == "" || len(peer.Roles) == 0 || len(peerTokenCiphertext) == 0 || len(peerTokenHash) != 32 {
		return fmt.Errorf("eMSP Credentials and encrypted peer token are required")
	}
	peer.Token = ""
	credentialsJSON, err := json.Marshal(peer)
	if err != nil {
		return fmt.Errorf("marshal eMSP Credentials: %w", err)
	}
	command, err := r.pool.Exec(ctx, `
		UPDATE cpo_emsp_registration SET
			emsp_credentials=$1::jsonb,
			peer_token_ciphertext=$2,
			peer_token_hash=$3,
			pending_sent_token_ciphertext=NULL,
			pending_sent_token_hash=NULL,
			is_registered=TRUE,
			updated_at=NOW()
		WHERE singleton_id=1`, string(credentialsJSON), peerTokenCiphertext, peerTokenHash)
	if err != nil {
		return fmt.Errorf("complete CPO-to-eMSP registration: %w", err)
	}
	if command.RowsAffected() != 1 {
		return fmt.Errorf("pending CPO-to-eMSP registration was not found")
	}
	return nil
}

// this func below storing next cpo token while retaining the currently active token and peer token until successful remote Put response
func (r *Postgres) SaveCPOSenderPendingRotation(ctx context.Context, sentTokenCiphertext, sentTokenHash []byte) error {
	if err := r.ready(); err != nil {
		return err
	}
	if len(sentTokenCiphertext) == 0 || len(sentTokenHash) != 32 {
		return fmt.Errorf("encrypted pending CPO token and SHA-256 hash are required")
	}
	command, err := r.pool.Exec(ctx, `
		UPDATE cpo_emsp_registration SET
			pending_sent_token_ciphertext=$1,
			pending_sent_token_hash=$2,
			updated_at=NOW()
		WHERE singleton_id=1 AND is_registered=TRUE`, sentTokenCiphertext, sentTokenHash)
	if err != nil {
		return fmt.Errorf("save pending CPO token rotation: %w", err)
	}
	if command.RowsAffected() != 1 {
		return fmt.Errorf("registered CPO-to-eMSP peer was not found")
	}
	return nil
}

// i am promoting the pending cpo token and helping newly issued esmsp token returned by a successful Put, with this function.
func (r *Postgres) CompleteCPOSenderRotation(ctx context.Context, peer models.OCPICredentials, peerTokenCiphertext, peerTokenHash []byte) error {
	if err := r.ready(); err != nil {
		return err
	}
	if strings.TrimSpace(peer.URL) == "" || len(peer.Roles) == 0 || len(peerTokenCiphertext) == 0 || len(peerTokenHash) != 32 {
		return fmt.Errorf("updated eMSP Credentials and encrypted peer token are required")
	}
	peer.Token = ""
	credentialsJSON, err := json.Marshal(peer)
	if err != nil {
		return fmt.Errorf("marshal rotated eMSP Credentials: %w", err)
	}
	command, err := r.pool.Exec(ctx, `
		UPDATE cpo_emsp_registration SET
			emsp_credentials=$1::jsonb,
			sent_token_ciphertext=pending_sent_token_ciphertext,
			sent_token_hash=pending_sent_token_hash,
			pending_sent_token_ciphertext=NULL,
			pending_sent_token_hash=NULL,
			peer_token_ciphertext=$2,
			peer_token_hash=$3,
			is_registered=TRUE,
			updated_at=NOW()
		WHERE singleton_id=1
		  AND is_registered=TRUE
		  AND pending_sent_token_ciphertext IS NOT NULL
		  AND pending_sent_token_hash IS NOT NULL`, string(credentialsJSON), peerTokenCiphertext, peerTokenHash)
	if err != nil {
		return fmt.Errorf("complete CPO-to-eMSP token rotation: %w", err)
	}
	if command.RowsAffected() != 1 {
		return fmt.Errorf("pending CPO token rotation was not found")
	}
	return nil
}

// removing a token staged for a rejected Put.
func (r *Postgres) ClearCPOSenderPendingRotation(ctx context.Context) error {
	if err := r.ready(); err != nil {
		return err
	}
	if _, err := r.pool.Exec(ctx, `
		UPDATE cpo_emsp_registration SET
			pending_sent_token_ciphertext=NULL,
			pending_sent_token_hash=NULL,
			updated_at=NOW()
		WHERE singleton_id=1`); err != nil {
		return fmt.Errorf("clear pending CPO token rotation: %w", err)
	}
	return nil
}

// this func remove reverse registration state
func (r *Postgres) DeleteCPOSenderRegistration(ctx context.Context) error {
	if err := r.ready(); err != nil {
		return err
	}
	if _, err := r.pool.Exec(ctx, `DELETE FROM cpo_emsp_registration WHERE singleton_id=1`); err != nil {
		return fmt.Errorf("delete CPO-to-eMSP registration: %w", err)
	}
	return nil
}
