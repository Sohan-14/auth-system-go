package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"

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
