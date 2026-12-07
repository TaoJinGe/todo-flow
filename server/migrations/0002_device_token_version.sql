-- Device token version enables refresh-token rotation:
-- every successful refresh increments the version, invalidating older refresh tokens.
ALTER TABLE devices ADD COLUMN token_version integer NOT NULL DEFAULT 1;