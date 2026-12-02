package usecase

import (
	"context"
	"log/slog"
	"time"

	"github.com/sohan-14/auth-system-go/internal/modules/auth/internal/domain"
)

const (
	maxSessionTokenLen = 128
	touchInterval      = time.Hour
)

// Authenticate resolves a bearer token to its session.
type Authenticate struct {
	sessionRepository SessionRepository
	tokenGenerator    TokenGenerator
	log               *slog.Logger
}

// NewAuthenticate build Authenticate
func NewAuthenticate(
	sessionRepository SessionRepository,
	tokenGenerator TokenGenerator,
	log *slog.Logger,
) *Authenticate {
	return &Authenticate{
		sessionRepository: sessionRepository,
		tokenGenerator:    tokenGenerator,
		log:               log,
	}
}

// GetByTokenHash returns the session for rawToken
// raw token is hashed here
func (a *Authenticate) GetByTokenHash(ctx context.Context, rawToken string) (*domain.ActiveSession, error) {
	if rawToken == "" || len(rawToken) > maxSessionTokenLen {
		return nil, domain.ErrSessionInvalid
	}
	session, err := a.sessionRepository.GetByTokenHash(
		ctx,
		a.tokenGenerator.Hash(rawToken),
	)
	if err != nil {
		return nil, err
	}

	if time.Since(session.LastUsedAt) > touchInterval {
		if err := a.sessionRepository.Touch(ctx, session.Token); err != nil {
			a.log.WarnContext(ctx, "touch session failed", "error", err)
		}
	}

	return session, nil
}
