package model

import "time"

type MFAMethod struct {
	ID        string    `db:"id"`
	UserID    string    `db:"user_id"`
	Type      string    `db:"type"`
	Secret    *string   `db:"secret"`
	IsEnabled bool      `db:"is_enabled"`
	CreatedAt time.Time `db:"created_at"`
}

type MFAChallenge struct {
	ID          string    `db:"id"`
	UserID      string    `db:"user_id"`
	MFAMethodID string    `db:"mfa_method_id"`
	Code        string    `db:"code"`
	ExpiresAt   time.Time `db:"expires_at"`
	Used        bool      `db:"used"`
}
