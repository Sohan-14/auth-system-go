package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/sohan-14/auth-system-go/internal/apperr"
	"github.com/sohan-14/auth-system-go/internal/modules/auth/internal/adapters/postgres/db"
	"github.com/sohan-14/auth-system-go/internal/modules/auth/internal/domain"
)

// UpdatePasswordHash replaces the stored hash
func (repository *UserRepository) UpdatePasswordHash(
	ctx context.Context, id uuid.UUID, passwordHash string,
) error {
	n, err := repository.q.UpdateUserPasswordHash(ctx, db.UpdateUserPasswordHashParams{
		ID:           id,
		PasswordHash: passwordHash,
	})
	switch {
	case err != nil:
		return apperr.Internal("update password hash", err)
	case n == 0:
		return domain.ErrUserNotFound
	}
	return nil
}
