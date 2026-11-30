package app

import (
	"context"
	"io"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/sohan-14/auth-system-go/internal/apperr"
	"github.com/sohan-14/auth-system-go/internal/modules/auth"
	"github.com/sohan-14/auth-system-go/internal/platform/config"
	"github.com/sohan-14/auth-system-go/internal/platform/database"
	"github.com/sohan-14/auth-system-go/internal/platform/health"
	"github.com/sohan-14/auth-system-go/internal/platform/httpserver"
	"github.com/sohan-14/auth-system-go/internal/platform/httpx"
	"github.com/sohan-14/auth-system-go/internal/platform/logger"
	"github.com/sohan-14/auth-system-go/internal/platform/mailer"
	"github.com/sohan-14/auth-system-go/internal/platform/middleware"
	"github.com/sohan-14/auth-system-go/internal/platform/router"
	"golang.org/x/sync/errgroup"
)

// Run builds every dependency, serves until SIGINT/SIGTERM, then shuts down in
// reverse order. Deferred calls run before main sees the returned error.
func Run(ctx context.Context,
	getenv func(string) string,
	stdout io.Writer) error {
	// config
	cfg, err := config.Load(getenv)
	if err != nil {
		return err
	}

	// logger
	log := logger.Setup(stdout, &cfg.Logger)
	log.Info("starting", "app", cfg.App.Name, "env", cfg.App.Environment)

	// graceful shutdown
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() { // after the first signal, a second Ctrl+C kills the process
		<-ctx.Done()
		stop()
	}()

	// database
	db, err := database.New(ctx, &cfg.Database, log)
	if err != nil {
		return err
	}
	defer db.Close()

	hc := health.New(log)
	hc.Add("database", db.Health)

	// error writer
	errorWriter := httpx.NewErrorWriter(log)

	// router
	r := router.New(
		http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			errorWriter.Write(w, req, apperr.NotFound("route_not_found", "The requested resource does not exist."))
		}),
		http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			errorWriter.Write(w, req, apperr.MethodNotAllowed("method_not_allowed", "Method not allowed for this resource."))
		}),
	)

	// Operational endpoints: unversioned and unauthenticated.
	r.HandleFunc("GET /healthz", hc.Live)
	r.HandleFunc("GET /readyz", hc.Ready)

	// global middleware
	handler := middleware.Chain(r,
		middleware.RequestID,
		middleware.AccessLog(log),
		middleware.Recover(log, errorWriter.Write),
		middleware.MaxBodySize(cfg.HTTP.MaxBodyBytes, errorWriter.Write),
	)

	// SMTP Mailer
	smtpMailer, err := mailer.NewSMTP(&cfg.Mail)
	if err != nil {
		return err
	}

	_ = smtpMailer.Send(ctx, mailer.Message{To: "me@example.com", Subject: "test", Text: "hello"})

	// api group
	apiGroup := r.Group("/api")

	authModule := auth.New(db, &cfg.Auth, errorWriter, log, smtpMailer)
	authModule.RegisterRoutes(apiGroup)

	// server
	srv := httpserver.New(&cfg.HTTP, log, handler)
	srv.OnDrain(hc.Drain)

	g, gctx := errgroup.WithContext(ctx)

	g.Go(func() error {
		return srv.Run(gctx)
	})
	g.Go(func() error {
		return authModule.Run(gctx)
	})

	if err := g.Wait(); err != nil {
		return err
	}

	log.Info("stopped")
	return nil
}
