-- +goose Up
CREATE TABLE mfa_challenges (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL,
    mfa_method_id UUID NOT NULL,
    code TEXT NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    used BOOLEAN DEFAULT FALSE
);

CREATE INDEX idx_mfa_challenges_user_id ON mfa_challenges(user_id);

-- +goose Down
DROP TABLE mfa_challenges;