package auth

import (
	"context"
	"log/slog"
	"time"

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
	v1Handler       *v1.Handler
	authenticate    *usecase.Authenticate
	cleanupSessions *usecase.CleanupSessions
	errorWriter     *httpx.ErrorWriter
	log             *slog.Logger
	authConfig      *config.Auth
	mailer          mailer.Mailer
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

	hasher := password.NewArgon2idHasher()
	tokenGenerator := token.NewGenerator()

	registerUsecase := usecase.NewRegister(userRepository, hasher)
	loginUsecase := usecase.NewLogin(userRepository, sessionRepository, hasher, tokenGenerator, authConfig.SessionTTL)
	meUsecase := usecase.NewMe(userRepository)
	logoutUsecase := usecase.NewLogout(sessionRepository)
	changePasswordUsecase := usecase.NewChangePassword(
		database,
		userRepository,
		sessionRepository,
		hasher,
		tokenGenerator,
	)

	authenticateUsecase := usecase.NewAuthenticate(sessionRepository, tokenGenerator)
	cleanupSessionsUsecase := usecase.NewCleanupSessions(sessionRepository)

	return &Module{
		v1Handler: v1.NewHandler(
			registerUsecase,
			loginUsecase,
			meUsecase,
			logoutUsecase,
			changePasswordUsecase,
			errorWriter,
		),
		authenticate:    authenticateUsecase,
		cleanupSessions: cleanupSessionsUsecase,
		errorWriter:     errorWriter,
		log:             log,
		authConfig:      authConfig,
		mailer:          mailer,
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
			UserID:      session.UserID,
			SessionHash: session.Token,
		}), nil
	}
}

// RegisterRoutes registers the v1 routes
func (m *Module) RegisterRoutes(router *router.Router) {
	authRouter := router.Group("/v1/auth")
	publicRouter := authRouter.Group("")
	protectedRouter := authRouter.Group("", middleware.Authenticate(
		m.Verifier(),
		m.errorWriter.Write,
	))

	m.v1Handler.Routes(publicRouter, protectedRouter)
}

// Run executes the module's background work (expired-session cleanup).
func (m *Module) Run(ctx context.Context) error {
	t := time.NewTicker(cleanupInterval)
	defer t.Stop()

	for {
		m.cleanup(ctx)
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
		}
	}
}

func (m *Module) cleanup(ctx context.Context) {
	n, err := m.cleanupSessions.Clean(ctx)
	switch {
	case err != nil && ctx.Err() == nil:
		m.log.ErrorContext(ctx, "session cleanup failed", "removed", n, "error", err)
	case n > 0:
		m.log.InfoContext(ctx, "expired sessions removed", "count", n)
	}
}
