-- +goose Up
CREATE TABLE api_tokens (
    api_token_id SERIAL PRIMARY KEY,
    created_at TIMESTAMP NOT NULL DEFAULT (NOW() AT TIME ZONE 'UTC'),

    user_id INT NOT NULL REFERENCES users(user_id) ON DELETE CASCADE,
    organization_id INT NOT NULL REFERENCES organizations(organization_id) ON DELETE CASCADE,

    name VARCHAR(100) NOT NULL,
    token_hash CHAR(64) NOT NULL UNIQUE,  -- SHA-256 (hex); the plain token is never stored
    scopes TEXT[] NOT NULL,

    last_used_at TIMESTAMP,
    revoked_at TIMESTAMP,

    CONSTRAINT valid_api_token_scopes CHECK (
        CARDINALITY(scopes) > 0
        AND scopes <@ ARRAY['financial:read', 'financial:write']
    )
);

CREATE INDEX idx_api_tokens_user_id ON api_tokens(user_id);

-- +goose Down
DROP TABLE IF EXISTS api_tokens;
