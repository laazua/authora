CREATE TABLE IF NOT EXISTS application_credentials (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    application_id UUID NOT NULL REFERENCES applications(id),
    client_id VARCHAR(64) NOT NULL,
    secret_hash TEXT NOT NULL,
    status VARCHAR(32) NOT NULL DEFAULT 'active',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    revoked_at TIMESTAMPTZ NULL,
    CONSTRAINT application_credentials_client_id_uq UNIQUE (client_id),
    CONSTRAINT application_credentials_status_chk CHECK (status IN ('active', 'disabled', 'revoked'))
);

CREATE INDEX IF NOT EXISTS idx_application_credentials_application_id ON application_credentials(application_id);
CREATE INDEX IF NOT EXISTS idx_application_credentials_client_id ON application_credentials(client_id);
