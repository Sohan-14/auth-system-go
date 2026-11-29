package usecase

import (
	"context"

	"github.com/google/uuid"
	"github.com/sohan-14/auth-system-go/internal/modules/auth/internal/domain"
)

// UserRepository stores users port
type UserRepository interface {
	Create(ctx context.Context, userParams *domain.UserParams) (*domain.User, error)
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error)
	UpdatePasswordHash(ctx context.Context, id uuid.UUID, passwordHash string) error
}

// PasswordHasher turns a plaintext password into a storable hash. and verify also
type PasswordHasher interface {
	Hash(password string) (string, error)
	Verify(hash, password string) (bool, error)
}

// SessionRepository stores sessions port
type SessionRepository interface {
	Create(ctx context.Context, sessionParams domain.SessionParams) (*domain.Session, error)
	GetByTokenHash(ctx context.Context, tokenHash string) (*domain.Session, error)
	Delete(ctx context.Context, tokenHash string) error
	DeleteAllByUser(ctx context.Context, userID uuid.UUID) error
	DeleteAllByUserExceptCurrent(ctx context.Context, userID uuid.UUID, tokenHash string) error
	DeleteExpired(ctx context.Context, limit int) (int64, error)
}

// TokenGenerator creates session tokens
type TokenGenerator interface {
	New() (token string, hash string)
	Hash(token string) string
}

// TxManager runs fn in one database transaction. Repository calls made with
// the ctx given to fn commit or roll back together; an error from fn rolls
// everything back and is returned unchanged.
type TxManager interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}
