package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/sohan-14/auth-system-go/internal/modules/auth/internal/domain"
)

// Session starts a session for an already-authenticated user.
type Session struct {
	sessionRepository SessionRepository
	tokenGenerator    TokenGenerator
}

// NewSession build the
func NewSession(
	sessionRepository SessionRepository,
	tokenGenerator TokenGenerator,
) *Session {
	return &Session{
		sessionRepository: sessionRepository,
		tokenGenerator:    tokenGenerator,
	}
}

// Create generate token and store the session
func (s *Session) Create(
	ctx context.Context,
	userId uuid.UUID,
) (*domain.Session, error) {
	token, tokenHash := s.tokenGenerator.New()
	session, err := s.sessionRepository.Create(ctx, domain.SessionParams{
		TokenHash: tokenHash,
		UserID:    userId,
		ExpiresAt: time.Now().Add(domain.SessionTTL),
	})
	if err != nil {
		return nil, err
	}

	session.Token = token
	return session, nil
}
