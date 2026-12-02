package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/sohan-14/auth-system-go/internal/apperr"
	"github.com/sohan-14/auth-system-go/internal/modules/auth/internal/adapters/postgres/db"
	"github.com/sohan-14/auth-system-go/internal/modules/auth/internal/domain"
	"github.com/sohan-14/auth-system-go/internal/platform/database"
)

// SessionRepository stores sessions in PostgreSQL.
type SessionRepository struct {
	q *db.Queries
}

// NewSessionRepository build the SessionRepository
func NewSessionRepository(database *database.Database) *SessionRepository {
	return &SessionRepository{q: db.New(database)}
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
		UserAgent: in.Device.UserAgent,
		Ip:        in.Device.IP,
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
	tokenHash string,
) (*domain.ActiveSession, error) {
	session, err := repository.q.GetSessionByTokenHash(ctx, tokenHash)
	switch {
	case err == nil:
		return &domain.ActiveSession{
			ID:            session.ID,
			Token:         session.TokenHash,
			UserID:        session.UserID,
			CreatedAt:     session.CreatedAt,
			ExpiresAt:     session.ExpiresAt,
			EmailVerified: session.EmailVerified,
			LastUsedAt:    session.LastUsedAt,
		}, nil
	case errors.Is(err, pgx.ErrNoRows):
		return nil, domain.ErrSessionInvalid
	default:
		return nil, apperr.Internal("get session", err)
	}
}

// Touch records activity for the session.
func (repository *SessionRepository) Touch(ctx context.Context, tokenHash string) error {
	if err := repository.q.TouchSession(ctx, tokenHash); err != nil {
		return apperr.Internal("touch session", err)
	}
	return nil
}

// ListByUser returns the user's unexpired sessions, most recently used first.
func (repository *SessionRepository) ListByUser(ctx context.Context, userID uuid.UUID) ([]domain.SessionInfo, error) {
	sessions, err := repository.q.ListUserSessions(ctx, userID)
	if err != nil {
		return nil, apperr.Internal("list sessions", err)
	}

	out := make([]domain.SessionInfo, len(sessions))
	for i, session := range sessions {
		out[i] = domain.SessionInfo{
			ID: session.ID,
			Device: domain.Device{
				UserAgent: session.UserAgent,
				IP:        session.Ip,
			},
			CreatedAt:  session.CreatedAt,
			LastUsedAt: session.LastUsedAt,
		}
	}
	return out, nil
}

// DeleteByID removes one session of userID, or returns domain.ErrSessionNotFound.
func (repository *SessionRepository) DeleteByID(ctx context.Context, userID, sessionID uuid.UUID) error {
	rowsAffected, err := repository.q.DeleteUserSessionByID(ctx, db.DeleteUserSessionByIDParams{
		ID:     sessionID,
		UserID: userID,
	})

	switch {
	case err != nil:
		return apperr.Internal("delete session", err)
	case rowsAffected == 0:
		return domain.ErrSessionNotFound
	}
	return nil
}

// Delete removes the session with the given token hash.
func (repository *SessionRepository) Delete(
	ctx context.Context,
	tokenHash string,
) error {
	rowsAffected, err := repository.q.DeleteSession(ctx, tokenHash)
	if err != nil {
		return apperr.Internal("delete session", err)
	}

	if rowsAffected == 0 {
		return domain.ErrSessionInvalid
	}

	return nil
}

// DeleteAllByUser removes the sessions for the user
func (repository *SessionRepository) DeleteAllByUser(
	ctx context.Context,
	userId uuid.UUID,
) error {
	_, err := repository.q.DeleteUserSessions(ctx, userId)

	if err != nil {
		return apperr.Internal("delete user sessions", err)
	}

	return nil
}

// DeleteAllByUserExceptCurrent removes the session user except current one
func (repository *SessionRepository) DeleteAllByUserExceptCurrent(
	ctx context.Context,
	userID uuid.UUID,
	tokenHash string,
) error {
	rowsAffected, err := repository.q.DeleteUserSessionsExceptCurrent(ctx, db.DeleteUserSessionsExceptCurrentParams{
		UserID:    userID,
		TokenHash: tokenHash,
	})
	if err != nil {
		return apperr.Internal("delete user sessions except current", err)
	}

	if rowsAffected == 0 {
		return domain.ErrSessionInvalid
	}

	return nil
}

// DeleteExpired delete the expired session
func (repository *SessionRepository) DeleteExpired(
	ctx context.Context,
	limit int,
) (int64, error) {
	//nolint:gosec // key length is validated against math.MaxUint32
	rowsAffected, err := repository.q.DeleteExpiredSessions(ctx, int32(limit))
	if err != nil {
		return 0, apperr.Internal("delete expired sessions", err)
	}
	return rowsAffected, nil
}
