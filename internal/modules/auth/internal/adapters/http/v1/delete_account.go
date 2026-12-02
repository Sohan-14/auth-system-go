package v1

import (
	"net/http"

	"github.com/sohan-14/auth-system-go/internal/apperr"
	"github.com/sohan-14/auth-system-go/internal/modules/auth/internal/usecase"
	"github.com/sohan-14/auth-system-go/internal/platform/authctx"
	"github.com/sohan-14/auth-system-go/internal/platform/httpx"
)

type deleteAccountRequest struct {
	Password string `json:"password"`
}

// DeleteAccount handles POST /delete-account. On success the account and all
// its sessions are gone.
func (h *Handler) DeleteAccount(w http.ResponseWriter, r *http.Request) {
	id, ok := authctx.From(r.Context())
	if !ok {
		h.ew.Write(w, r, apperr.Internal("delete account without identity", nil))
		return
	}

	var req deleteAccountRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		h.ew.Write(w, r, err)
		return
	}

	err := h.deleteAccount.Delete(r.Context(), usecase.DeleteAccountInput{
		UserID:   id.UserID,
		Password: req.Password,
	})
	if err != nil {
		h.ew.Write(w, r, err)
		return
	}
	if err := httpx.WriteJSON(w, http.StatusNoContent, nil); err != nil {
		h.ew.Write(w, r, err)
	}
}
