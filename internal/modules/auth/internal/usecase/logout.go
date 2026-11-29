package usecase

import "context"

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

// DeleteSession deletes the session. It is idempotent: logging out twice is fine.
func (l *Logout) DeleteSession(
	ctx context.Context,
	tokenHash string,
) error {
	return l.sessionRepository.Delete(ctx, tokenHash)
}
