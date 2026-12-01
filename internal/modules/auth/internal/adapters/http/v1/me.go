package v1

import (
	"net/http"

	"github.com/sohan-14/auth-system-go/internal/apperr"
	"github.com/sohan-14/auth-system-go/internal/platform/authctx"
	"github.com/sohan-14/auth-system-go/internal/platform/httpx"
)

// Me handles GET /auth/me
func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	id, ok := authctx.From(r.Context())
	if !ok {
		h.ew.Write(w, r, apperr.Internal("me without identity", nil))
		return
	}

	user, err := h.me.GetByID(r.Context(), id.UserID)
	if err != nil {
		h.ew.Write(w, r, err)
		return
	}

	if err := httpx.WriteJSON(w, http.StatusOK, meResponse{
		User: userResponse{
			ID:            user.ID.String(),
			Email:         user.Email,
			EmailVerified: user.EmailVerified,
			CreatedAt:     user.CreatedAt,
			UpdatedAt:     user.UpdatedAt,
		},
	}); err != nil {
		h.ew.Write(w, r, err)
		return
	}
}
