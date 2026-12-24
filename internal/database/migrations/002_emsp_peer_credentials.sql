-- happening parties that register with emsp's inbound credentials endpoint. Both peer and emsp issued tokens i stored outside credentials json
CREATE TABLE IF NOT EXISTS emsp_peer_credentials (
    singleton_id SMALLINT PRIMARY KEY CHECK (singleton_id = 1),
    peer_country_code CHAR(2) NOT NULL,
    peer_party_id CHAR(3) NOT NULL,
    peer_credentials JSONB NOT NULL,
    peer_token_ciphertext BYTEA NOT NULL,
    peer_token_hash BYTEA NOT NULL,
    issued_token_ciphertext BYTEA NOT NULL,
    issued_token_hash BYTEA NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
