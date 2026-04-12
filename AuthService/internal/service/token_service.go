package service

type tokenService struct {
	secret string
}

func NewTokenService(secret string) TokenService {
	return &tokenService{
		secret: secret,
	}
}

func (s *tokenService) GenerateAccessToken(userID string) (string, error)
func (s *tokenService) GenerateRefreshToken(userID string) (string, error)
func (s *tokenService) ValidateToken(token string) (string, error)
func (s *tokenService) ExtractUserID(token string) (string, error)
func (s *tokenService) ExtractTokenType(token string) (string, error)
