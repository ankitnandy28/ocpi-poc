-- storing the cpo issued credentials token encrypted so GET /credentials can return it after restart. 
-- existing rows are staying Null: their stored hash continues to authenticate requests, but a one-way hash cannot reconstruct raw token
ALTER TABLE cpo_peer_credentials
    ADD COLUMN IF NOT EXISTS issued_token_ciphertext BYTEA;
