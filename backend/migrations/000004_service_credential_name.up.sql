ALTER TABLE application_credentials ADD COLUMN IF NOT EXISTS name VARCHAR(128);
ALTER TABLE application_credentials ADD COLUMN IF NOT EXISTS description TEXT;
