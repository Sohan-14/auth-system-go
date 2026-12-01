package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/sohan-14/auth-system-go/internal/apperr"
	"github.com/sohan-14/auth-system-go/internal/platform/authctx"
)

// Verifier validates a bearer token and returns
// a context carrying the caller's identity
type Verifier func(ctx context.Context, token string) (context.Context, error)

// Authenticate requires a valid "Authorization: Bearer <token>" header.
func Authenticate(verify Verifier, onError ErrorHandler) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				token, ok := bearerToken(r)
				if !ok {
					onError(w, r, apperr.Unauthorized("missing_token", "Authentication required."))
					return
				}

				ctx, err := verify(r.Context(), token)
				if err != nil {
					onError(w, r, err)
					return
				}

				next.ServeHTTP(w, r.WithContext(ctx))
			},
		)
	}
}

// RequireVerified rejects callers whose email is not verified with
// 403 email_not_verified. It must run after Authenticate.
func RequireVerified(onError ErrorHandler) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				id, ok := authctx.From(r.Context())
				if !ok {
					onError(w, r, apperr.Internal("require verified without identity", nil))
					return
				}

				if !id.EmailVerified {
					onError(w, r, apperr.Forbidden("email_not_verified", "Verify your email address to use this feature."))
					return
				}
				next.ServeHTTP(w, r)
			},
		)
	}
}

func bearerToken(r *http.Request) (string, bool) {
	scheme, token, ok := strings.Cut(r.Header.Get("Authorization"), " ")
	token = strings.TrimSpace(token)
	return token, ok && strings.EqualFold(scheme, "Bearer") && token != ""
}
