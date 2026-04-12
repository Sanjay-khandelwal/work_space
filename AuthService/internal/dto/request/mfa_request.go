package request

type VerifyOTPRequest struct {
	UserID string `json:"user_id" validate:"required,uuid4"`
	Code   string `json:"code" validate:"required,len=6"`
}

type VerifyEmailRequest struct {
	UserID string `json:"user_id" validate:"required,uuid4"`
	Code   string `json:"code" validate:"required,len=6"`
}
