package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sohan-14/auth-system-go/internal/apperr"
	"github.com/sohan-14/auth-system-go/internal/modules/auth/internal/adapters/postgres/db"
	"github.com/sohan-14/auth-system-go/internal/modules/auth/internal/domain"
	"github.com/sohan-14/auth-system-go/internal/platform/database"
)

// ResetPasswordCodeRepository handles the reset password codes
type ResetPasswordCodeRepository struct {
	q *db.Queries
}

// NewResetPasswordCodeRepository builds ResetPasswordCodeRepository
func NewResetPasswordCodeRepository(
	database *database.Database,
) *ResetPasswordCodeRepository {
	return &ResetPasswordCodeRepository{
		q: db.New(database),
	}
}

// Save store reset password codes
func (repository *ResetPasswordCodeRepository) Save(
	ctx context.Context,
	userId uuid.UUID,
	codeHash string,
	expiresAt time.Time,
	cooldown time.Duration,
) error {
	rowsAffected, err := repository.q.SaveResetPasswordCode(ctx, db.SaveResetPasswordCodeParams{
		UserID:          userId,
		CodeHash:        codeHash,
		ExpiresAt:       expiresAt,
		CooldownSeconds: int32(cooldown.Seconds()),
	})

	switch {
	case err != nil:
		return apperr.Internal("save reset password code", err)
	case rowsAffected == 0:
		return domain.ErrForgotPassword
	}
	return nil
}

// TakeAttempt counts one attempt and returns the stored hash.
func (repository *ResetPasswordCodeRepository) TakeAttempt(
	ctx context.Context,
	userID uuid.UUID,
	maxAttempts int,
) (string, error) {
	//nolint:gosec // G115: maxAttempts is validated within positive int32 bounds
	codeHash, err := repository.q.TakeResetPasswordAttempt(ctx, db.TakeResetPasswordAttemptParams{
		UserID:      userID,
		MaxAttempts: int32(maxAttempts),
	})

	switch {
	case err == nil:
		return codeHash, nil
	case errors.Is(err, pgx.ErrNoRows):
		return "", domain.ErrInvalidCode
	default:
		return "", apperr.Internal("take reset password attempt", err)
	}
}

// DeleteExpired removes up to limit expired codes and returns how many.
func (r *ResetPasswordCodeRepository) DeleteExpired(ctx context.Context, limit int) (int64, error) {
	n, err := r.q.DeleteExpiredResetPasswordCodes(ctx, int32(limit))
	if err != nil {
		return 0, apperr.Internal("delete expired verification codes", err)
	}
	return n, nil
}
