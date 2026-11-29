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
			ID:           user.ID,
			Email:        user.Email,
			PasswordHash: user.PasswordHash,
			CreatedAt:    user.CreatedAt,
			UpdatedAt:    user.UpdatedAt,
		}, nil
	case errors.Is(err, pgx.ErrNoRows):
		return nil, domain.ErrUserNotFound
	default:
		return nil, apperr.Internal("get user by id", err)
	}
}
