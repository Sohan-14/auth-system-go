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

// VerificationCodeRepository stores email verification tokens.
type VerificationCodeRepository struct {
	q *db.Queries
}

// NewVerificationCodeRepository build VerificationCodeRepository
func NewVerificationCodeRepository(database *database.Database) *VerificationCodeRepository {
	return &VerificationCodeRepository{q: db.New(database)}
}

// Save stores a fresh code, or returns domain.ErrResendTooSoon during the cooldown.
func (repository *VerificationCodeRepository) Save(
	ctx context.Context,
	userID uuid.UUID,
	codeHash string,
	expiresAt time.Time,
	cooldown time.Duration,
) error {
	n, err := repository.q.SaveEmailVerificationCode(ctx, db.SaveEmailVerificationCodeParams{
		UserID:          userID,
		CodeHash:        codeHash,
		ExpiresAt:       expiresAt,
		CooldownSeconds: int32(cooldown.Seconds()),
	})

	switch {
	case err != nil:
		return apperr.Internal("save verification code", err)
	case n == 0:
		return domain.ErrResendTooSoon
	}
	return nil
}

// Ensure stores a fresh code only if the user has no usable one.
func (r *VerificationCodeRepository) Ensure(ctx context.Context, userID uuid.UUID, tokenHash string, expiresAt time.Time, maxAttempts int) (bool, error) {
	//nolint:gosec // G115: maxAttempts is validated within positive int32 bounds
	n, err := r.q.EnsureEmailVerificationCode(ctx, db.EnsureEmailVerificationCodeParams{
		UserID:      userID,
		CodeHash:    tokenHash,
		ExpiresAt:   expiresAt,
		MaxAttempts: int32(maxAttempts),
	})
	if err != nil {
		return false, apperr.Internal("ensure verification code", err)
	}
	return n > 0, nil
}

// TakeAttempt counts one attempt and returns the stored hash.
func (repository *VerificationCodeRepository) TakeAttempt(
	ctx context.Context,
	userID uuid.UUID,
	maxAttempts int,
) (string, error) {
	//nolint:gosec // G115: maxAttempts is validated within positive int32 bounds
	codeHash, err := repository.q.TakeEmailVerificationAttempt(ctx, db.TakeEmailVerificationAttemptParams{
		UserID:      userID,
		MaxAttempts: int32(maxAttempts),
	})

	switch {
	case err == nil:
		return codeHash, nil
	case errors.Is(err, pgx.ErrNoRows):
		return "", domain.ErrInvalidCode
	default:
		return "", apperr.Internal("take verification attempt", err)
	}

}

// Delete removes the user's code.
func (repository *VerificationCodeRepository) Delete(
	ctx context.Context, userID uuid.UUID,
) error {
	if err := repository.q.DeleteEmailVerificationCode(ctx, userID); err != nil {
		return apperr.Internal("delete verification code", err)
	}
	return nil
}

// DeleteExpired removes up to limit expired codes and returns how many.
func (r *VerificationCodeRepository) DeleteExpired(ctx context.Context, limit int) (int64, error) {
	n, err := r.q.DeleteExpiredEmailVerificationCodes(ctx, int32(limit))
	if err != nil {
		return 0, apperr.Internal("delete expired verification codes", err)
	}
	return n, nil
}
