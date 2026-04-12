package service

import "context"

type authService struct{}

func NewAuthService(tokenService *TokenService) AuthService {
	return &authService{}
}

// Registration & login
func (s *authService) Register(ctx context.Context, userID, email, password string) error
func (s *authService) Login(ctx context.Context, email, password string) (accessToken string, refreshToken string, err error)

// Session management
func (s *authService) Logout(ctx context.Context, refreshToken string) error
func (s *authService) RefreshToken(ctx context.Context, refreshToken string) (string, string, error)

// Password management
func (s *authService) ChangePassword(ctx context.Context, userID, oldPassword, newPassword string) error
func (s *authService) RequestPasswordReset(ctx context.Context, email string) error
func (s *authService) ResetPassword(ctx context.Context, token, newPassword string) error

// Verification
func (s *authService) VerifyEmail(ctx context.Context, userID, code string) error
func (s *authService) VerifyOTP(ctx context.Context, userID, code string) error
