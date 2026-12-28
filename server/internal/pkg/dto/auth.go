package dto

import "time"

// RequestMeta carries request metadata needed for credential audit logging.
type RequestMeta struct {
	ClientIP  string
	UserAgent string
}

type LoginRequest struct {
	Account  string `json:"account"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"currentPassword"`
	NewPassword     string `json:"newPassword"`
}

type LoginResponse struct {
	AccessToken string       `json:"accessToken"`
	ExpiresAt   time.Time    `json:"expiresAt"`
	User        UserResponse `json:"user"`
}

type ActivationInfo struct {
	Organization string `json:"organization"`
	Username     string `json:"username"`
}
