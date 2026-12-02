package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/sohan-14/auth-system-go/internal/modules/auth/internal/domain"
)

// UserRepository stores users port
type UserRepository interface {
	Create(ctx context.Context, userParams *domain.UserParams) (*domain.User, error)
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error)
	UpdatePasswordHash(ctx context.Context, id uuid.UUID, passwordHash string) error
	MarkEmailVerified(ctx context.Context, id uuid.UUID) error
	Delete(ctx context.Context, id uuid.UUID) error
}

// PasswordHasher turns a plaintext password into a storable hash. and verify also
type PasswordHasher interface {
	Hash(password string) (string, error)
	Verify(hash, password string) (bool, error)
}

// SessionRepository stores sessions port
type SessionRepository interface {
	Create(ctx context.Context, sessionParams domain.SessionParams) (*domain.Session, error)
	GetByTokenHash(ctx context.Context, tokenHash string) (*domain.ActiveSession, error)
	Delete(ctx context.Context, tokenHash string) error
	DeleteAllByUser(ctx context.Context, userID uuid.UUID) error
	DeleteAllByUserExceptCurrent(ctx context.Context, userID uuid.UUID, tokenHash string) error
	DeleteExpired(ctx context.Context, limit int) (int64, error)
	Touch(ctx context.Context, tokenHash string) error
	ListByUser(ctx context.Context, userID uuid.UUID) ([]domain.SessionInfo, error)
	DeleteByID(ctx context.Context, userID, sessionID uuid.UUID) error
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

// VerificationCodeRepository stores email verification codes
type VerificationCodeRepository interface {
	Save(ctx context.Context, userID uuid.UUID, codeHash string, expiresAt time.Time, cooldown time.Duration) error
	TakeAttempt(ctx context.Context, userID uuid.UUID, maxAttempts int) (string, error)
	Delete(ctx context.Context, userID uuid.UUID) error
	Ensure(ctx context.Context, userID uuid.UUID, codeHash string, expiresAt time.Time, maxAttempts int) (created bool, err error)
}

// ResetPasswordCodeRepository store reset password code
type ResetPasswordCodeRepository interface {
	Save(ctx context.Context, userID uuid.UUID, codeHash string, expiresAt time.Time, cooldown time.Duration) error
	TakeAttempt(ctx context.Context, userID uuid.UUID, maxAttempts int) (string, error)
}

// CodeGenerator creates short numeric verification codes.
type CodeGenerator interface {
	// New returns a random code for the user and the hash to store.
	New() (code string, hash string)
	// Matches reports whether code matches a stored hash, in constant time.
	Matches(code string, hash string) bool
}

// VerificationSender delivers a verification token to a user's email.
type VerificationSender interface {
	SendVerification(ctx context.Context, to string, code string) error
}
