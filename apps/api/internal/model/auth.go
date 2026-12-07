package model

import "time"

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type RegisterRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
	Name     string `json:"name" validate:"required,min=1,max=100"`
}

type VerifyEmailRequest struct {
	VerificationToken string `json:"verification_token"`
	Code              string `json:"code"`
}

type EmailVerification struct {
	ID        string
	UserID    string
	CodeHash  string
	ExpiresAt time.Time
	Attempts  int
}

type GoogleAuthRequest struct {
	IDToken string `json:"id_token" validate:"required"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
}

type AuthResponse struct {
	User                 *User      `json:"user"`
	Tokens               *TokenPair `json:"tokens"`
	VerificationToken    string     `json:"verification_token,omitempty"`
	RequiresVerification bool       `json:"requires_verification,omitempty"`
}
