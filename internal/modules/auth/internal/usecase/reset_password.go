package usecase

import (
	"context"

	"github.com/sohan-14/auth-system-go/internal/modules/auth/internal/domain"
)

// ResetPassword reset the password
type ResetPassword struct {
	userRepository              UserRepository
	resetPasswordCodeRepository ResetPasswordCodeRepository
	sessionRepository           SessionRepository
	codeGenerator               CodeGenerator
	hasher                      PasswordHasher
}

// NewResetPassword build ResetPassword
func NewResetPassword(
	userRepository UserRepository,
	resetPasswordCodeRepository ResetPasswordCodeRepository,
	sessionRepository SessionRepository,
	codeGenerator CodeGenerator,
	hasher PasswordHasher,

) *ResetPassword {
	return &ResetPassword{
		userRepository:              userRepository,
		resetPasswordCodeRepository: resetPasswordCodeRepository,
		sessionRepository:           sessionRepository,
		codeGenerator:               codeGenerator,
		hasher:                      hasher,
	}
}

// ResetPasswordInput take input for resetting the password
type ResetPasswordInput struct {
	Email    string
	Code     string
	Password string
}

// Reset reset the password
func (r *ResetPassword) Reset(
	ctx context.Context, in ResetPasswordInput,
) error {
	parsedEmail, parseCode, err := domain.ParseResetPassword(in.Email, in.Code, in.Password)
	if err != nil {
		return err
	}

	user, err := r.userRepository.GetByEmail(ctx, parsedEmail)
	if err != nil {
		return err
	}

	codeHash, err := r.resetPasswordCodeRepository.TakeAttempt(ctx, user.ID, domain.ForgotPasswordMaxAttempts)
	if err != nil {
		return err
	}

	ok := r.codeGenerator.Matches(parseCode, codeHash)
	if !ok {
		return domain.ErrInvalidCode
	}

	if ok, err := r.hasher.Verify(user.PasswordHash, in.Password); err != nil {
		return err
	} else if ok {
		return domain.ErrSamePreviousPassword
	}

	passwordHash, err := r.hasher.Hash(in.Password)
	if err != nil {
		return err
	}

	if err := r.userRepository.UpdatePasswordHash(ctx, user.ID, passwordHash); err != nil {
		return err
	}

	_ = r.sessionRepository.DeleteAllByUser(ctx, user.ID)

	return nil
}
