package v1

import (
	"net/http"

	"github.com/sohan-14/auth-system-go/internal/apperr"
	"github.com/sohan-14/auth-system-go/internal/modules/auth/internal/usecase"
	"github.com/sohan-14/auth-system-go/internal/platform/authctx"
	"github.com/sohan-14/auth-system-go/internal/platform/httpx"
)

type changePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

// ChangePassword handles POST /auth/change-password. On success every session of the
// caller is gone, so the client must log in again.
func (h *Handler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	id, ok := authctx.From(r.Context())
	if !ok {
		h.ew.Write(w, r, apperr.Internal("change password without identity", nil))
		return
	}

	var req changePasswordRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		h.ew.Write(w, r, err)
		return
	}

	if err := h.changePassword.Update(r.Context(), usecase.ChangePasswordInput{
		UserID:          id.UserID,
		SessionHash:     id.SessionHash,
		CurrentPassword: req.CurrentPassword,
		NewPassword:     req.NewPassword,
	}); err != nil {
		h.ew.Write(w, r, err)
		return
	}

	if err := httpx.WriteJSON(w, http.StatusNoContent, nil); err != nil {
		h.ew.Write(w, r, err)
	}

}
