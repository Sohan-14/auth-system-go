package v1

import "time"

type userResponse struct {
	ID            string    `json:"id"`
	Email         string    `json:"email"`
	EmailVerified bool      `json:"email_verified"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type sessionResponse struct {
	ID        string    `json:"id"`
	Token     string    `json:"token"`
	UserID    string    `json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
}

type loginResponse struct {
	userResponse    `json:"user"`
	sessionResponse `json:"session"`
}

type registerResponse struct {
	userResponse    `json:"user"`
	sessionResponse `json:"session"`
}

type meResponse struct {
	User userResponse `json:"user"`
}
