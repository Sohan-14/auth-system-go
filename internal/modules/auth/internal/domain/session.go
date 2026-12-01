package domain

import (
	"time"

	"github.com/google/uuid"
)

// Session is a login session. Only the hash of its token is ever stored.
type Session struct {
	ID        uuid.UUID
	Token     string
	UserID    uuid.UUID
	CreatedAt time.Time
	ExpiresAt time.Time
}

// ActiveSession is a active session.
type ActiveSession struct {
	Session
	EmailVerified bool
}

// SessionParams is an session that has not been stored yet
type SessionParams struct {
	TokenHash string
	UserID    uuid.UUID
	ExpiresAt time.Time
}
