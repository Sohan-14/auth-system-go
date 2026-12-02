package usecase

import (
	"context"
	"log/slog"
	"time"

	"github.com/sohan-14/auth-system-go/internal/modules/auth/internal/domain"
)

// Login hold the repository
type Login struct {
	userRepository             UserRepository
	sessionRepository          SessionRepository
	verificationCodeRepository VerificationCodeRepository
	verificationSender         VerificationSender
	hasher                     PasswordHasher
	tokenGenerator             TokenGenerator
	codeGenerator              CodeGenerator
	sessionTTL                 time.Duration
	log                        *slog.Logger
}

// NewLogin build the Login with repository
func NewLogin(
	userRepository UserRepository,
	sessionRepository SessionRepository,
	verificationCodeRepository VerificationCodeRepository,
	verificationSender VerificationSender,
	hasher PasswordHasher,
	tokenGenerator TokenGenerator,
	codeGenerator CodeGenerator,
	sessionTTL time.Duration,
	log *slog.Logger,
) *Login {
	return &Login{
		userRepository:             userRepository,
		sessionRepository:          sessionRepository,
		verificationCodeRepository: verificationCodeRepository,
		verificationSender:         verificationSender,
		hasher:                     hasher,
		tokenGenerator:             tokenGenerator,
		codeGenerator:              codeGenerator,
		sessionTTL:                 sessionTTL,
		log:                        log,
	}
}

// LoginInput is the raw data for registration.
type LoginInput struct {
	Email    string
	Password string
	Device   domain.Device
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
		Device:    in.Device,
	})
	if err != nil {
		return nil, nil, err
	}

	if !user.EmailVerified {
		l.ensureVerificationCode(ctx, user)
	}

	session.Token = token
	return user, session, nil
}

// ensureVerificationCode sends a new code only if the user has no usable one,
// so repeated logins never replace the code the user is about to type. It is
// best effort: the user can always use resend.
func (l *Login) ensureVerificationCode(ctx context.Context, user *domain.User) {
	code, hash := l.codeGenerator.New()
	expiresAt := time.Now().Add(domain.VerificationCodeTTL)

	created, err := l.verificationCodeRepository.Ensure(ctx, user.ID, hash, expiresAt, domain.VerificationMaxAttempts)
	if err != nil {
		l.log.WarnContext(ctx, "ensure verification code failed", "user_id", user.ID, "error", err)
		return
	}
	if !created {
		return
	}

	sendCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), sendTimeout)
	defer cancel()
	if err := l.verificationSender.SendVerification(sendCtx, user.Email, code); err != nil {
		l.log.WarnContext(ctx, "send verification email failed", "user_id", user.ID, "error", err)
	}
}
