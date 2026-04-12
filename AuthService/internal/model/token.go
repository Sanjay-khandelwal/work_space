package model

import "time"

type RefreshToken struct {
	ID         string    `db:"id"`
	UserID     string    `db:"user_id"`
	TokenHash  string    `db:"token_hash"`
	IssuedAt   time.Time `db:"issued_at"`
	ExpiresAt  time.Time `db:"expires_at"`
	Revoked    bool      `db:"revoked"`
	ReplacedBy *string   `db:"replaced_by"`
	DeviceInfo *string   `db:"device_info"`
	IPAddress  *string   `db:"ip_address"`
}

type JWTBlacklist struct {
	ID        string    `db:"id"`
	JTI       string    `db:"jti"`
	UserID    *string   `db:"user_id"`
	Reason    *string   `db:"reason"`
	ExpiresAt time.Time `db:"expires_at"`
	CreatedAt time.Time `db:"created_at"`
}
