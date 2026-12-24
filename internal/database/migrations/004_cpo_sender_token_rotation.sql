-- storing a pending cpo token during cedentials Put rotation.
-- The active token will stay available while emsp corrects the replacement
-- a successful reply promotes pending values, while rejected Put can discard them.
ALTER TABLE cpo_emsp_registration
    ADD COLUMN IF NOT EXISTS pending_sent_token_ciphertext BYTEA,
    ADD COLUMN IF NOT EXISTS pending_sent_token_hash BYTEA;

ALTER TABLE cpo_emsp_registration
    ADD CONSTRAINT cpo_emsp_pending_token_pair_check
    CHECK (
        (pending_sent_token_ciphertext IS NULL AND pending_sent_token_hash IS NULL)
        OR
        (pending_sent_token_ciphertext IS NOT NULL
         AND pending_sent_token_hash IS NOT NULL
         AND octet_length(pending_sent_token_hash) = 32)
    );
