package model

import "time"

type LoginAttempt struct {
	ID            string    `db:"id"`
	Email         *string   `db:"email"`
	UserID        *string   `db:"user_id"`
	IPAddress     *string   `db:"ip_address"`
	Success       bool      `db:"success"`
	FailureReason *string   `db:"failure_reason"`
	AttemptedAt   time.Time `db:"attempted_at"`
}
