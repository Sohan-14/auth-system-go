package usecase

import (
	"context"
	"log/slog"
	"time"

	"github.com/sohan-14/auth-system-go/internal/modules/auth/internal/domain"
)

// ForgotPassword send verification code to a user email
type ForgotPassword struct {
	userRepository          UserRepository
	resetPasswordRepository ResetPasswordCodeRepository
	codeGenerator           CodeGenerator
	verificationSender      VerificationSender
	log                     *slog.Logger
}

// NewForgotPassword builds ForgotPassword
func NewForgotPassword(
	userRepository UserRepository,
	resetPasswordRepository ResetPasswordCodeRepository,
	codeGenerator CodeGenerator,
	verificationSender VerificationSender,
	log *slog.Logger,
) *ForgotPassword {
	return &ForgotPassword{
		userRepository:          userRepository,
		resetPasswordRepository: resetPasswordRepository,
		codeGenerator:           codeGenerator,
		verificationSender:      verificationSender,
		log:                     log,
	}
}

// SendForgotPasswordCode store code and send to the email
func (f *ForgotPassword) SendForgotPasswordCode(
	ctx context.Context, email string,
) error {
	parseEmail, err := domain.ParseForgotPassword(email)
	if err != nil {
		return err
	}

	user, err := f.userRepository.GetByEmail(ctx, parseEmail)
	if err != nil {
		return err
	}

	code, codeHash := f.codeGenerator.New()
	expiresAt := time.Now().Add(domain.ForgotPasswordCodeTTL)

	if err := f.resetPasswordRepository.Save(
		ctx,
		user.ID,
		codeHash,
		expiresAt,
		domain.ForgotPasswordResendCooldown,
	); err != nil {
		return err
	}

	if err := f.verificationSender.SendVerification(ctx, user.Email, code); err != nil {
		f.log.WarnContext(ctx, "send forgot password email failed", "user_id", user.ID, "error", err)
	}

	return nil
}
