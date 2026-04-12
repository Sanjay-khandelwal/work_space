package service

import "context"

type AuthService interface {

	// Registration & login
	Register(ctx context.Context, userID, email, password string) error
	Login(ctx context.Context, email, password string) (accessToken string, refreshToken string, err error)

	// Session management
	Logout(ctx context.Context, refreshToken string) error
	RefreshToken(ctx context.Context, refreshToken string) (string, string, error)

	// Password management
	ChangePassword(ctx context.Context, userID, oldPassword, newPassword string) error
	RequestPasswordReset(ctx context.Context, email string) error
	ResetPassword(ctx context.Context, token, newPassword string) error

	// Verification
	VerifyEmail(ctx context.Context, userID, code string) error
	VerifyOTP(ctx context.Context, userID, code string) error
}

type TokenService interface {

	// Token generation
	GenerateAccessToken(userID string) (string, error)
	GenerateRefreshToken(userID string) (string, error)

	// Token validation
	ValidateToken(token string) (string, error)

	// Helpers (used in middleware & gateway)
	ExtractUserID(token string) (string, error)
	ExtractTokenType(token string) (string, error)
}
