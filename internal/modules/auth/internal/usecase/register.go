package usecase

import (
	"context"

	"github.com/sohan-14/auth-system-go/internal/apperr"
	"github.com/sohan-14/auth-system-go/internal/modules/auth/internal/domain"
)

// Register hold the repository
type Register struct {
	userRepository UserRepository
	hasher         PasswordHasher
}

// NewRegister build the register with port
func NewRegister(
	userRepository UserRepository,
	hasher PasswordHasher,
) *Register {
	return &Register{userRepository: userRepository, hasher: hasher}
}

// RegisterInput is the raw data for registration.
type RegisterInput struct {
	Email    string
	Password string
}

// Create validates the input and stores the user.
func (r *Register) Create(
	ctx context.Context,
	in RegisterInput,
) (*domain.User, error) {
	email, err := domain.ParseRegistration(in.Email, in.Password)
	if err != nil {
		return nil, err
	}

	passwordHash, err := r.hasher.Hash(in.Password)
	if err != nil {
		return nil, apperr.Internal("hash password", err)
	}

	user, err := r.userRepository.Create(ctx, &domain.UserParams{
		Email:        email,
		PasswordHash: passwordHash,
	})
	if err != nil {
		return nil, err
	}

	return user, nil
}
