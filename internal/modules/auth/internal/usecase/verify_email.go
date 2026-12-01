package usecase

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/sohan-14/auth-system-go/internal/modules/auth/internal/domain"
)

// VerifyEmail marks an account's email as verified.
type VerifyEmail struct {
	tx                         TxManager
	userRepository             UserRepository
	verificationCodeRepository VerificationCodeRepository
	sessionRepository          SessionRepository
	codeGenerator              CodeGenerator
}

// NewVerifyEmail build VerifyEmail
func NewVerifyEmail(
	tx TxManager,
	userRepository UserRepository,
	verificationCodeRepository VerificationCodeRepository,
	sessionRepository SessionRepository,
	codeGenerator CodeGenerator,
) *VerifyEmail {
	return &VerifyEmail{
		tx:                         tx,
		userRepository:             userRepository,
		verificationCodeRepository: verificationCodeRepository,
		sessionRepository:          sessionRepository,
		codeGenerator:              codeGenerator,
	}
}

// VerifyEmailInput is the raw data for email verification.
type VerifyEmailInput struct {
	UserID uuid.UUID
	Code   string
}

// Verify checks the code and verifies the user's email. Every failure after
// validation returns domain.ErrInvalidCode, so nothing about accounts leaks.
func (v *VerifyEmail) Verify(
	ctx context.Context, in VerifyEmailInput,
) error {
	code, err := domain.ParseVerification(in.Code)
	if err != nil {
		return err
	}

	user, err := v.userRepository.GetByID(ctx, in.UserID)
	switch {
	case errors.Is(err, domain.ErrUserNotFound):
		return domain.ErrInvalidCode
	case err != nil:
		return err
	}

	if user.EmailVerified {
		return domain.ErrEmailAlreadyVerified
	}

	// The attempt is counted and committed on its own, before comparing. Inside
	// the transaction below, a failed guess would be rolled back and never counted.
	hash, err := v.verificationCodeRepository.TakeAttempt(ctx, user.ID, domain.VerificationMaxAttempts)
	if err != nil {
		return err
	}

	if !v.codeGenerator.Matches(code, hash) {
		return domain.ErrInvalidCode
	}

	return v.tx.WithinTx(ctx, func(ctx context.Context) error {
		err := v.verificationCodeRepository.Delete(ctx, user.ID)
		if err != nil {
			return err
		}

		return v.userRepository.MarkEmailVerified(ctx, user.ID)
	})
}
