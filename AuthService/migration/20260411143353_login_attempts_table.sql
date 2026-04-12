-- +goose Up
CREATE TABLE login_attempts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email TEXT,
    user_id UUID,
    ip_address TEXT,
    success BOOLEAN DEFAULT FALSE,
    failure_reason TEXT,
    attempted_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_login_attempts_email ON login_attempts(email);
CREATE INDEX idx_login_attempts_user_id ON login_attempts(user_id);

-- +goose Down
DROP TABLE login_attempts;