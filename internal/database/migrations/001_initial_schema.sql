-- my initialschema for cpo inbound peer Credentials, cpo charging data, emsp outgoing registration, and emsp cached charging data. 
-- Later migrations add emsp inbound peer and cpoinitiated registration records
CREATE TABLE IF NOT EXISTS cpo_peer_credentials (
    singleton_id SMALLINT PRIMARY KEY CHECK (singleton_id = 1),
    peer_country_code CHAR(2) NOT NULL,
    peer_party_id CHAR(3) NOT NULL,
    peer_credentials JSONB NOT NULL,
    peer_token_ciphertext BYTEA NOT NULL,
    issued_token_hash BYTEA NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS cpo_locations (
    country_code CHAR(2) NOT NULL,
    party_id CHAR(3) NOT NULL,
    location_id VARCHAR(36) NOT NULL,
    last_updated TIMESTAMPTZ NOT NULL,
    payload JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (country_code, party_id, location_id)
);

CREATE TABLE IF NOT EXISTS cpo_evses (
    country_code CHAR(2) NOT NULL,
    party_id CHAR(3) NOT NULL,
    location_id VARCHAR(36) NOT NULL,
    evse_uid VARCHAR(36) NOT NULL,
    last_updated TIMESTAMPTZ NOT NULL,
    payload JSONB NOT NULL,
    PRIMARY KEY (country_code, party_id, location_id, evse_uid),
    FOREIGN KEY (country_code, party_id, location_id)
        REFERENCES cpo_locations (country_code, party_id, location_id)
        ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS cpo_connectors (
    country_code CHAR(2) NOT NULL,
    party_id CHAR(3) NOT NULL,
    location_id VARCHAR(36) NOT NULL,
    evse_uid VARCHAR(36) NOT NULL,
    connector_id VARCHAR(36) NOT NULL,
    last_updated TIMESTAMPTZ NOT NULL,
    payload JSONB NOT NULL,
    PRIMARY KEY (country_code, party_id, location_id, evse_uid, connector_id),
    FOREIGN KEY (country_code, party_id, location_id, evse_uid)
        REFERENCES cpo_evses (country_code, party_id, location_id, evse_uid)
        ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS emsp_registration (
    singleton_id SMALLINT PRIMARY KEY CHECK (singleton_id = 1),
    cpo_base_url VARCHAR(255) NOT NULL,
    locations_url VARCHAR(255) NOT NULL,
    cpo_credentials JSONB NOT NULL,
    cpo_token_ciphertext BYTEA NOT NULL,
    cpo_token_hash BYTEA NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS emsp_locations (
    country_code CHAR(2) NOT NULL,
    party_id CHAR(3) NOT NULL,
    location_id VARCHAR(36) NOT NULL,
    last_updated TIMESTAMPTZ NOT NULL,
    payload JSONB NOT NULL,
    received_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (country_code, party_id, location_id)
);

CREATE TABLE IF NOT EXISTS emsp_evses (
    country_code CHAR(2) NOT NULL,
    party_id CHAR(3) NOT NULL,
    location_id VARCHAR(36) NOT NULL,
    evse_uid VARCHAR(36) NOT NULL,
    last_updated TIMESTAMPTZ NOT NULL,
    payload JSONB NOT NULL,
    PRIMARY KEY (country_code, party_id, location_id, evse_uid),
    FOREIGN KEY (country_code, party_id, location_id)
        REFERENCES emsp_locations (country_code, party_id, location_id)
        ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS emsp_connectors (
    country_code CHAR(2) NOT NULL,
    party_id CHAR(3) NOT NULL,
    location_id VARCHAR(36) NOT NULL,
    evse_uid VARCHAR(36) NOT NULL,
    connector_id VARCHAR(36) NOT NULL,
    last_updated TIMESTAMPTZ NOT NULL,
    payload JSONB NOT NULL,
    PRIMARY KEY (country_code, party_id, location_id, evse_uid, connector_id),
    FOREIGN KEY (country_code, party_id, location_id, evse_uid)
        REFERENCES emsp_evses (country_code, party_id, location_id, evse_uid)
        ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_cpo_locations_last_updated
    ON cpo_locations (last_updated);

CREATE INDEX IF NOT EXISTS idx_emsp_locations_last_updated
    ON emsp_locations (last_updated);
