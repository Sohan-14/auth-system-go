package usecase

import (
	"context"
	"time"

	"github.com/sohan-14/auth-system-go/internal/modules/auth/internal/domain"
)

// Login hold the repository
type Login struct {
	userRepository    UserRepository
	sessionRepository SessionRepository
	hasher            PasswordHasher
	tokenGenerator    TokenGenerator
	sessionTTL        time.Duration
}

// NewLogin build the Login with repository
func NewLogin(
	userRepository UserRepository,
	sessionRepository SessionRepository,
	hasher PasswordHasher,
	tokenGenerator TokenGenerator,
	sessionTTL time.Duration,
) *Login {
	return &Login{
		userRepository:    userRepository,
		sessionRepository: sessionRepository,
		hasher:            hasher,
		tokenGenerator:    tokenGenerator,
		sessionTTL:        sessionTTL,
	}
}

// LoginInput is the raw data for registration.
type LoginInput struct {
	Email    string
	Password string
}

// GetByEmail validates the input,
// get the user by email and password checking
func (l *Login) GetByEmail(
	ctx context.Context,
	in LoginInput,
) (*domain.User, *domain.Session, error) {
	email, err := domain.ParseLogin(in.Email, in.Password)
	if err != nil {
		return nil, nil, err
	}

	user, err := l.userRepository.GetByEmail(ctx, email)
	if err != nil {
		return nil, nil, err
	}

	ok, err := l.hasher.Verify(user.PasswordHash, in.Password)
	if err != nil {
		return nil, nil, err
	}
	if !ok {
		return nil, nil, domain.ErrInvalidCredentials
	}

	token, tokenHash := l.tokenGenerator.New()
	session, err := l.sessionRepository.Create(ctx, domain.SessionParams{
		TokenHash: tokenHash,
		UserID:    user.ID,
		ExpiresAt: time.Now().Add(l.sessionTTL),
	})
	if err != nil {
		return nil, nil, err
	}

	session.Token = token
	return user, session, nil
}
