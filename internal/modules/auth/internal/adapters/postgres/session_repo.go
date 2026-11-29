package postgres

import (
	"context"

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
