package usecase

import (
	"context"
	"log/slog"
	"time"

	"github.com/sohan-14/auth-system-go/internal/apperr"
	"github.com/sohan-14/auth-system-go/internal/modules/auth/internal/domain"
)

const sendTimeout = 15 * time.Second

// Register creates an account and sends its verification email.
type Register struct {
	tx                         TxManager
	userRepository             UserRepository
	verificationCodeRepository VerificationCodeRepository
	sessionRepository          SessionRepository
	hasher                     PasswordHasher
	codeGenerator              CodeGenerator
	tokenGenerator             TokenGenerator
	verificationSender         VerificationSender
	sessionTTL                 time.Duration
	log                        *slog.Logger
}

// NewRegister build the register with port
func NewRegister(
	tx TxManager,
	userRepository UserRepository,
	verificationCodeRepository VerificationCodeRepository,
	sessionRepository SessionRepository,
	hasher PasswordHasher,
	codeGenerator CodeGenerator,
	tokenGenerator TokenGenerator,
	verificationSender VerificationSender,
	sessionTTL time.Duration,
	log *slog.Logger,
) *Register {
	return &Register{
		tx:                         tx,
		userRepository:             userRepository,
		verificationCodeRepository: verificationCodeRepository,
		sessionRepository:          sessionRepository,
		hasher:                     hasher,
		codeGenerator:              codeGenerator,
		tokenGenerator:             tokenGenerator,
		verificationSender:         verificationSender,
		sessionTTL:                 sessionTTL,
		log:                        log,
	}
}

// RegisterInput is the raw data for registration.
type RegisterInput struct {
	Email    string
	Password string
	Device   domain.Device
}

// Create validates, hashes, stores and send verification token
func (r *Register) Create(
	ctx context.Context,
	in RegisterInput,
) (*domain.User, *domain.Session, error) {
	email, err := domain.ParseRegistration(in.Email, in.Password)
	if err != nil {
		return nil, nil, err
	}

	passwordHash, err := r.hasher.Hash(in.Password)
	if err != nil {
		return nil, nil, apperr.Internal("hash password", err)
	}

	code, codeHash := r.codeGenerator.New()
	expiresAt := time.Now().Add(domain.VerificationCodeTTL)

	var (
		user    *domain.User
		session *domain.Session
	)
	err = r.tx.WithinTx(ctx, func(ctx context.Context) error {
		var err error
		user, err = r.userRepository.Create(ctx, &domain.UserParams{
			Email:        email,
			PasswordHash: passwordHash,
		})
		if err != nil {
			return err
		}

		token, tokenHash := r.tokenGenerator.New()
		session, err = r.sessionRepository.Create(ctx, domain.SessionParams{
			TokenHash: tokenHash,
			UserID:    user.ID,
			ExpiresAt: time.Now().Add(r.sessionTTL),
			Device:    in.Device,
		})
		if err != nil {
			return err
		}
		session.Token = token

		return r.verificationCodeRepository.Save(ctx, user.ID, codeHash, expiresAt, domain.VerificationResendCooldown)

	})
	if err != nil {
		return nil, nil, err
	}

	sendCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), sendTimeout)
	defer cancel()

	if err := r.verificationSender.SendVerification(sendCtx, user.Email, code); err != nil {
		r.log.WarnContext(ctx, "send verification email failed", "user_id", user.ID, "error", err)
	}

	return user, session, nil
}
