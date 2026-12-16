ALTER TABLE application_credentials ADD COLUMN IF NOT EXISTS last_used_at TIMESTAMPTZ;
