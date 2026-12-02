package domain

import (
	"time"

	"github.com/google/uuid"
)

// Device describes the client that started a session.
type Device struct {
	UserAgent string
	IP        string
}

// Session is a login session. Only the hash of its token is ever stored.
type Session struct {
	ID         uuid.UUID
	Token      string
	UserID     uuid.UUID
	CreatedAt  time.Time
	ExpiresAt  time.Time
	LastUsedAt time.Time
	Device     Device
	Current    bool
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
	Device    Device
}

// SessionInfo is what a user sees about one of their sessions. It never
// carries the token hash.
type SessionInfo struct {
	ID         uuid.UUID
	Device     Device
	CreatedAt  time.Time
	LastUsedAt time.Time
}
