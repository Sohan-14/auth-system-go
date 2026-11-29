package usecase

import (
	"context"

	"github.com/google/uuid"
)

// Logout ends the session.
type Logout struct {
	sessionRepository SessionRepository
}

// NewLogout build the Logout
func NewLogout(
	sessionRepository SessionRepository,
) *Logout {
	return &Logout{
		sessionRepository: sessionRepository,
	}
}

// DeleteSession deletes the session
func (l *Logout) DeleteSession(
	ctx context.Context,
	tokenHash string,
) error {
	return l.sessionRepository.Delete(ctx, tokenHash)
}

// DeleteSessionsByUser deletes all sessions by the user
func (l *Logout) DeleteSessionsByUser(
	ctx context.Context,
	userID uuid.UUID,
) error {
	return l.sessionRepository.DeleteAllByUser(ctx, userID)
}
