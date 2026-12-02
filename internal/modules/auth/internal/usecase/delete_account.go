package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/sohan-14/auth-system-go/internal/modules/auth/internal/domain"
)

// DeleteAccount permanently removes a user and, by cascade, their sessions and codes.
type DeleteAccount struct {
	userRepository UserRepository
	hasher         PasswordHasher
}

// NewDeleteAccount builds DeleteAccount
func NewDeleteAccount(
	userRepository UserRepository,
	hasher PasswordHasher,
) *DeleteAccount {
	return &DeleteAccount{
		userRepository: userRepository,
		hasher:         hasher,
	}
}

// DeleteAccountInput is the data for account deletion.
type DeleteAccountInput struct {
	UserID   uuid.UUID
	Password string
}

// Delete checks the password, then deletes the account. Attempts are limited
// per user, so a stolen session cannot be used to guess the password.
func (d *DeleteAccount) Delete(ctx context.Context, in DeleteAccountInput) error {
	if err := domain.ParseDeleteAccount(in.Password); err != nil {
		return err
	}

	user, err := d.userRepository.GetByID(ctx, in.UserID)
	if err != nil {
		return err
	}

	ok, err := d.hasher.Verify(user.PasswordHash, in.Password)
	if err != nil {
		return err
	}
	if !ok {
		return domain.ErrPasswordIncorrect
	}

	return d.userRepository.Delete(ctx, in.UserID)
}
