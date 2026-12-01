package usecase

import (
	"context"

	"github.com/sohan-14/auth-system-go/internal/modules/auth/internal/domain"
)

const maxSessionTokenLen = 128

// Authenticate resolves a bearer token to its session.
type Authenticate struct {
	sessionRepository SessionRepository
	tokenGenerator    TokenGenerator
}

// NewAuthenticate build Authenticate
func NewAuthenticate(
	sessionRepository SessionRepository,
	tokenGenerator TokenGenerator,
) *Authenticate {
	return &Authenticate{
		sessionRepository: sessionRepository,
		tokenGenerator:    tokenGenerator,
	}
}

// GetByTokenHash returns the session for rawToken
// raw token is hashed here
func (a *Authenticate) GetByTokenHash(ctx context.Context, rawToken string) (*domain.ActiveSession, error) {
	if rawToken == "" || len(rawToken) > maxSessionTokenLen {
		return nil, domain.ErrSessionInvalid
	}
	return a.sessionRepository.GetByTokenHash(
		ctx,
		a.tokenGenerator.Hash(rawToken),
	)
}
