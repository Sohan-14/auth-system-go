package usecase

import (
	"context"

	"github.com/google/uuid"
	"github.com/sohan-14/auth-system-go/internal/modules/auth/internal/domain"
)

// Me returns the authenticated user's own account.
type Me struct {
	userRepository UserRepository
}

// NewMe build the me
func NewMe(userRepository UserRepository) *Me {
	return &Me{userRepository: userRepository}
}

// GetByID loads the account for userID.
func (m *Me) GetByID(ctx context.Context, userID uuid.UUID) (*domain.User, error) {
	user, err := m.userRepository.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return user, nil
}
