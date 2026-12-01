package v1

import (
	"net/http"

	"github.com/sohan-14/auth-system-go/internal/apperr"
	"github.com/sohan-14/auth-system-go/internal/platform/authctx"
	"github.com/sohan-14/auth-system-go/internal/platform/httpx"
)

// ResendVerification handles POST /auth/verify-email/resend for the caller.
func (h *Handler) ResendVerification(w http.ResponseWriter, r *http.Request) {
	id, ok := authctx.From(r.Context())
	if !ok { // the route is not behind Authenticate: a wiring bug
		h.ew.Write(w, r, apperr.Internal("resend verification without identity", nil))
		return
	}

	if err := h.resendVerification.Resend(r.Context(), id.UserID); err != nil {
		h.ew.Write(w, r, err)
		return
	}

	if err := httpx.WriteJSON(w, http.StatusNoContent, nil); err != nil {
		h.ew.Write(w, r, err)
	}
}
