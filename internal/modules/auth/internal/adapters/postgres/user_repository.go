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

// UserRepository stores users in PostgreSQL.
type UserRepository struct {
	q *db.Queries
}

// NewUserRepository accepts a pool and build the UserRepository
func NewUserRepository(database *database.Database) *UserRepository {
	return &UserRepository{q: db.New(database)}
}

// GetByID returns the user with the given ID
func (repository *UserRepository) GetByID(
	ctx context.Context,
	userId uuid.UUID,
) (*domain.User, error) {
	user, err := repository.q.GetUserByID(ctx, userId)
	switch {
	case err == nil:
		return &domain.User{
			ID:            user.ID,
			Email:         user.Email,
			PasswordHash:  user.PasswordHash,
			EmailVerified: user.EmailVerifiedAt.Valid,
			CreatedAt:     user.CreatedAt,
			UpdatedAt:     user.UpdatedAt,
		}, nil
	case errors.Is(err, pgx.ErrNoRows):
		return nil, domain.ErrUserNotFound
	default:
		return nil, apperr.Internal("get user by id", err)
	}
}

// MarkEmailVerified sets the verification time if not already set.
func (repository *UserRepository) MarkEmailVerified(
	ctx context.Context, id uuid.UUID,
) error {
	if err := repository.q.MarkUserEmailVerified(ctx, id); err != nil {
		return apperr.Internal("mark email verified", err)
	}
	return nil
}

// Delete removes the user, or returns domain.ErrUserNotFound.
func (r *UserRepository) Delete(ctx context.Context, id uuid.UUID) error {
	n, err := r.q.DeleteUser(ctx, id)
	switch {
	case err != nil:
		return apperr.Internal("delete user", err)
	case n == 0:
		return domain.ErrUserNotFound
	}
	return nil
}
