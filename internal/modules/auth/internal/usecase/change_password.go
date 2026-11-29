package usecase

import (
	"context"

	"github.com/google/uuid"
	"github.com/sohan-14/auth-system-go/internal/apperr"
	"github.com/sohan-14/auth-system-go/internal/modules/auth/internal/domain"
)

// ChangePassword replaces a user's password and ends all their sessions.
type ChangePassword struct {
	tx                TxManager
	userRepository    UserRepository
	sessionRepository SessionRepository
	hasher            PasswordHasher
	tokenGenerator    TokenGenerator
}

// NewChangePassword build ChangePassword
func NewChangePassword(
	tx TxManager,
	userRepository UserRepository,
	sessionRepository SessionRepository,
	hasher PasswordHasher,
	tokenGenerator TokenGenerator,
) *ChangePassword {
	return &ChangePassword{
		tx:                tx,
		userRepository:    userRepository,
		sessionRepository: sessionRepository,
		hasher:            hasher,
		tokenGenerator:    tokenGenerator,
	}
}

// ChangePasswordInput is the raw data for change password.
type ChangePasswordInput struct {
	UserID          uuid.UUID
	SessionHash     string
	CurrentPassword string
	NewPassword     string
}

// Update verifies the current password, stores the new hash,
// then deletes every session of the user.
func (c *ChangePassword) Update(
	ctx context.Context,
	in ChangePasswordInput,
) error {
	if err := domain.ParseChangePassword(in.CurrentPassword, in.NewPassword); err != nil {
		return err
	}

	user, err := c.userRepository.GetByID(ctx, in.UserID)
	if err != nil {
		return err
	}

	ok, err := c.hasher.Verify(user.PasswordHash, in.CurrentPassword)
	if err != nil {
		return apperr.Internal("verify password", err)
	}
	if !ok {
		return domain.ErrCurrentPasswordIncorrect
	}

	newPasswordHash, err := c.hasher.Hash(in.NewPassword)
	if err != nil {
		return apperr.Internal("hash password", err)
	}

	return c.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := c.userRepository.UpdatePasswordHash(ctx, in.UserID, newPasswordHash); err != nil {
			return err
		}
		return c.sessionRepository.DeleteAllByUserExceptCurrent(ctx, in.UserID, in.SessionHash)
	})
}
