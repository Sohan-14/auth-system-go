package usecase

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/sohan-14/auth-system-go/internal/modules/auth/internal/domain"
)

// ResendVerification replaces a user's verification token and emails the new one.
type ResendVerification struct {
	userRepository             UserRepository
	verificationCodeRepository VerificationCodeRepository
	codeGenerator              CodeGenerator
	verificationSender         VerificationSender
	log                        *slog.Logger
}

// NewResendVerification build ResendVerification
func NewResendVerification(
	userRepository UserRepository,
	verificationCodeRepository VerificationCodeRepository,
	codeGenerator CodeGenerator,
	verificationSender VerificationSender,
	log *slog.Logger,
) *ResendVerification {
	return &ResendVerification{
		userRepository:             userRepository,
		verificationCodeRepository: verificationCodeRepository,
		codeGenerator:              codeGenerator,
		verificationSender:         verificationSender,
	}
}

// Resend issues a fresh token (older ones stop working), then sends it. The
// user asked for this email, so unlike registration a send failure is reported.
func (r *ResendVerification) Resend(
	ctx context.Context, userID uuid.UUID,
) error {
	user, err := r.userRepository.GetByID(ctx, userID)
	if err != nil {
		return err
	}
	if user.EmailVerified {
		return domain.ErrEmailAlreadyVerified
	}

	code, hash := r.codeGenerator.New()
	expiresAt := time.Now().Add(domain.VerificationCodeTTL)

	// One statement, so no transaction. It fails with ErrResendTooSoon during the cooldown.
	if err := r.verificationCodeRepository.Save(ctx, user.ID, hash, expiresAt, domain.VerificationResendCooldown); err != nil {
		return err
	}
	if err := r.verificationSender.SendVerification(ctx, user.Email, code); err != nil {
		r.log.ErrorContext(ctx, "send verification email failed", "user_id", user.ID, "error", err)
	}
	return nil
}
