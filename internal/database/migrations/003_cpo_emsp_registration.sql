-- happening the cpo initiated side of symmetric credentials handshake. Token ciphertext and hashes are separate from public credentials json.
CREATE TABLE IF NOT EXISTS cpo_emsp_registration (
    singleton_id SMALLINT PRIMARY KEY CHECK (singleton_id = 1),
    emsp_credentials JSONB NOT NULL,
    sent_token_ciphertext BYTEA NOT NULL,
    sent_token_hash BYTEA NOT NULL,
    peer_token_ciphertext BYTEA,
    peer_token_hash BYTEA,
    is_registered BOOLEAN NOT NULL DEFAULT FALSE,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK ((is_registered = FALSE) OR (peer_token_ciphertext IS NOT NULL AND peer_token_hash IS NOT NULL))
);
