-- +goose Up

DO $$ BEGIN
    CREATE TYPE user_status AS ENUM ('ACTIVE', 'BLOCKED', 'DELETED');
EXCEPTION
    WHEN duplicate_object THEN null;
END $$;

DO $$ BEGIN
    CREATE TYPE mfa_type AS ENUM ('OTP', 'EMAIL', 'TOTP');
EXCEPTION
    WHEN duplicate_object THEN null;
END $$;

-- +goose Down

DROP TYPE IF EXISTS user_status;
DROP TYPE IF EXISTS mfa_type;