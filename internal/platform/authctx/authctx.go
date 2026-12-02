package authctx

import (
	"context"

	"github.com/google/uuid"
)

// Identity is the authenticated caller.
type Identity struct {
	UserID        uuid.UUID
	SessionID     uuid.UUID
	SessionHash   string
	EmailVerified bool
}

type ctxKey struct{}

// With returns a copy of ctx carrying id.
func With(ctx context.Context, id Identity) context.Context {
	return context.WithValue(ctx, ctxKey{}, id)
}

// From returns the caller stored by the authentication middleware.
func From(ctx context.Context) (Identity, bool) {
	id, ok := ctx.Value(ctxKey{}).(Identity)
	return id, ok
}
