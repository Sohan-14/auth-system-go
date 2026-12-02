package usecase

import (
	"context"

	"github.com/google/uuid"
)

// RevokeSession ends one of a user's sessions.
type RevokeSession struct {
	sessionRepository SessionRepository
}

// NewRevokeSession build RevokeSession
func NewRevokeSession(
	sessionRepository SessionRepository,
) *RevokeSession {
	return &RevokeSession{
		sessionRepository: sessionRepository,
	}
}

// Execute deletes sessionID if it belongs to userID, otherwise returns
// domain.ErrSessionNotFound. Revoking the current session works like logout.
func (uc *RevokeSession) Execute(ctx context.Context, userID, sessionID uuid.UUID) error {
	return uc.sessionRepository.DeleteByID(ctx, userID, sessionID)
}
