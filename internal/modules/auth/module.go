package auth

import (
	"context"
	"log/slog"
	"time"

	"github.com/sohan-14/auth-system-go/internal/modules/auth/internal/adapters/email"
	v1 "github.com/sohan-14/auth-system-go/internal/modules/auth/internal/adapters/http/v1"
	"github.com/sohan-14/auth-system-go/internal/modules/auth/internal/adapters/password"
	"github.com/sohan-14/auth-system-go/internal/modules/auth/internal/adapters/postgres"
	"github.com/sohan-14/auth-system-go/internal/modules/auth/internal/adapters/token"
	"github.com/sohan-14/auth-system-go/internal/modules/auth/internal/usecase"
	"github.com/sohan-14/auth-system-go/internal/platform/authctx"
	"github.com/sohan-14/auth-system-go/internal/platform/config"
	"github.com/sohan-14/auth-system-go/internal/platform/database"
	"github.com/sohan-14/auth-system-go/internal/platform/httpx"
	"github.com/sohan-14/auth-system-go/internal/platform/mailer"
	"github.com/sohan-14/auth-system-go/internal/platform/middleware"
	"github.com/sohan-14/auth-system-go/internal/platform/router"
)

const cleanupInterval = time.Hour

// Module is the public auth entry point.
type Module struct {
	v1Handler    *v1.Handler
	authenticate *usecase.Authenticate
	cleanup      *usecase.Cleanup
	errorWriter  *httpx.ErrorWriter
	log          *slog.Logger
	authConfig   *config.Auth
}

// New wires adapters, use cases and the HTTP handler.
func New(
	database *database.Database,
	authConfig *config.Auth,
	errorWriter *httpx.ErrorWriter,
	log *slog.Logger,
	mailer mailer.Mailer,
) *Module {

	userRepository := postgres.NewUserRepository(database)
	sessionRepository := postgres.NewSessionRepository(database)
	verificationCodeRepository := postgres.NewVerificationCodeRepository(database)
	resetPasswordCodeRepository := postgres.NewResetPasswordCodeRepository(database)

	hasher := password.NewArgon2idHasher()
	tokenGenerator := token.NewGenerator()
	codeGenerator := token.NewCodeGenerator()
	verificationSender := email.NewVerificationSender(mailer)

	registerUsecase := usecase.NewRegister(
		database,
		userRepository,
		verificationCodeRepository,
		sessionRepository,
		hasher,
		codeGenerator,
		tokenGenerator,
		verificationSender,
		authConfig.SessionTTL,
		log,
	)

	loginUsecase := usecase.NewLogin(
		userRepository,
		sessionRepository,
		verificationCodeRepository,
		verificationSender,
		hasher,
		tokenGenerator,
		codeGenerator,
		authConfig.SessionTTL,
		log,
	)
	meUsecase := usecase.NewMe(userRepository)
	logoutUsecase := usecase.NewLogout(sessionRepository)
	changePasswordUsecase := usecase.NewChangePassword(
		database,
		userRepository,
		sessionRepository,
		hasher,
		tokenGenerator,
	)
	verifyEmailUsecase := usecase.NewVerifyEmail(
		database,
		userRepository,
		verificationCodeRepository,
		sessionRepository,
		codeGenerator,
	)
	resendUsecase := usecase.NewResendVerification(
		userRepository,
		verificationCodeRepository,
		codeGenerator,
		verificationSender,
		log,
	)
	forgotPasswordUsecase := usecase.NewForgotPassword(
		userRepository,
		resetPasswordCodeRepository,
		codeGenerator,
		verificationSender,
		log,
	)
	resetPasswordUsecase := usecase.NewResetPassword(
		userRepository,
		resetPasswordCodeRepository,
		sessionRepository,
		codeGenerator,
		hasher,
	)
	listSessionsUsecase := usecase.NewListSessions(sessionRepository)
	revokeSessionUsecase := usecase.NewRevokeSession(sessionRepository)
	deleteAccountUsecase := usecase.NewDeleteAccount(userRepository, hasher)

	authenticateUsecase := usecase.NewAuthenticate(sessionRepository, tokenGenerator, log)
	cleanupUsecase := usecase.NewCleanup(
		usecase.CleanupTarget{Name: "sessions", Deleter: sessionRepository},
		usecase.CleanupTarget{Name: "email_verification_codes", Deleter: verificationCodeRepository},
		usecase.CleanupTarget{Name: "password_reset_codes", Deleter: resetPasswordCodeRepository},
	)

	return &Module{
		v1Handler: v1.NewHandler(
			registerUsecase,
			loginUsecase,
			meUsecase,
			logoutUsecase,
			changePasswordUsecase,
			verifyEmailUsecase,
			resendUsecase,
			forgotPasswordUsecase,
			resetPasswordUsecase,
			listSessionsUsecase,
			revokeSessionUsecase,
			deleteAccountUsecase,
			errorWriter,
		),
		authenticate: authenticateUsecase,
		cleanup:      cleanupUsecase,
		errorWriter:  errorWriter,
		log:          log,
		authConfig:   authConfig,
	}
}

// Verifier returns the token check for middleware.Authenticate.
func (m *Module) Verifier() func(ctx context.Context, rawToken string) (context.Context, error) {
	return func(ctx context.Context, rawToken string) (context.Context, error) {
		session, err := m.authenticate.GetByTokenHash(ctx, rawToken)
		if err != nil {
			return ctx, err
		}
		return authctx.With(ctx, authctx.Identity{
			UserID:        session.UserID,
			SessionHash:   session.Token,
			EmailVerified: session.EmailVerified,
		}), nil
	}
}

// RegisterRoutes registers the v1 routes
func (m *Module) RegisterRoutes(router *router.Router) {
	authRouter := router.Group("/v1/auth")

	publicRouter := authRouter.Group("")
	authenticatedRouter := authRouter.Group(
		"",
		middleware.Authenticate(m.Verifier(), m.errorWriter.Write),
	)
	verifiedRouter := authenticatedRouter.Group(
		"",
		middleware.RequireVerified(m.errorWriter.Write),
	)

	m.v1Handler.Routes(publicRouter, authenticatedRouter, verifiedRouter)
}

// Run executes the module's background work (expired-session cleanup).
func (m *Module) Run(ctx context.Context) error {
	t := time.NewTicker(cleanupInterval)
	defer t.Stop()

	for {
		m.runCleanup(ctx)
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
		}
	}
}

func (m *Module) runCleanup(ctx context.Context) {
	removed, err := m.cleanup.Clean(ctx)
	if err != nil && ctx.Err() == nil {
		m.log.ErrorContext(ctx, "cleanup failed", "error", err)
	}
	for name, n := range removed {
		if n > 0 {
			m.log.InfoContext(ctx, "expired rows removed", "kind", name, "count", n)
		}
	}
}
