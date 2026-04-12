-- +goose Up
CREATE TABLE mfa_methods (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL,
    type mfa_type,
    secret TEXT,
    is_enabled BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_mfa_methods_user_id ON mfa_methods(user_id);

-- +goose Down
DROP TABLE mfa_methods;