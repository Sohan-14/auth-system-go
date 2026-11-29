package domain

import (
	"time"

	"github.com/google/uuid"
)

// SessionTTL is how long a session stays valid after it is created.
const SessionTTL = 30 * 24 * time.Hour

// Session is a login session. Only the hash of its token is ever stored.
type Session struct {
	ID        uuid.UUID
	Token     string
	UserID    uuid.UUID
	CreatedAt time.Time
	ExpiresAt time.Time
}

// SessionParams is an session that has not been stored yet
type SessionParams struct {
	TokenHash string
	UserID    uuid.UUID
	ExpiresAt time.Time
}
