package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sohan-14/auth-system-go/internal/apperr"
	"github.com/sohan-14/auth-system-go/internal/modules/auth/internal/adapters/postgres/db"
	"github.com/sohan-14/auth-system-go/internal/modules/auth/internal/domain"
)

// SessionRepository stores sessions in PostgreSQL.
type SessionRepository struct {
	q *db.Queries
}

// NewSessionRepository build the SessionRepository
func NewSessionRepository(pool *pgxpool.Pool) *SessionRepository {
	return &SessionRepository{q: db.New(pool)}
}

// Create stores session into db.
func (repository *SessionRepository) Create(
	ctx context.Context,
	in domain.SessionParams,
) (*domain.Session, error) {
	session, err := repository.q.CreateSession(ctx, db.CreateSessionParams{
		TokenHash: in.TokenHash,
		UserID:    in.UserID,
		ExpiresAt: in.ExpiresAt,
	})
	if err != nil {
		return nil, apperr.Internal("create session", err)
	}
	return &domain.Session{
		ID:        session.ID,
		UserID:    session.UserID,
		CreatedAt: session.CreatedAt,
		ExpiresAt: session.ExpiresAt,
	}, nil
}

// GetByTokenHash returns the unexpired session, or domain.ErrSessionInvalid.
func (repository *SessionRepository) GetByTokenHash(
	ctx context.Context,
	token string,
) (*domain.Session, error) {
	session, err := repository.q.GetSessionByTokenHash(ctx, token)
	switch {
	case err == nil:
		return &domain.Session{
			ID:        session.ID,
			Token:     session.TokenHash,
			UserID:    session.UserID,
			CreatedAt: session.CreatedAt,
			ExpiresAt: session.ExpiresAt,
		}, nil
	case errors.Is(err, pgx.ErrNoRows):
		return nil, domain.ErrSessionInvalid
	default:
		return nil, apperr.Internal("get session", err)
	}

}
