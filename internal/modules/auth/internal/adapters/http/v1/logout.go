package v1

import (
	"net/http"

	"github.com/sohan-14/auth-system-go/internal/apperr"
	"github.com/sohan-14/auth-system-go/internal/platform/authctx"
	"github.com/sohan-14/auth-system-go/internal/platform/httpx"
)

// Logout handles POST /auth/logout. It ends the session that made the request.
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	id, ok := authctx.From(r.Context())
	if !ok {
		h.ew.Write(w, r, apperr.Internal("logout without identity", nil))
		return
	}

	if err := h.logout.DeleteSession(r.Context(), id.SessionHash); err != nil {
		h.ew.Write(w, r, err)
		return
	}

	if err := httpx.WriteJSON(w, http.StatusNoContent, nil); err != nil {
		h.ew.Write(w, r, err)
	}

}

// LogoutAll handles POST /auth/logout-all. It ends every session of the caller.
func (h *Handler) LogoutAll(w http.ResponseWriter, r *http.Request) {
	id, ok := authctx.From(r.Context())
	if !ok {
		h.ew.Write(w, r, apperr.Internal("logout all without identity", nil))
		return
	}

	if err := h.logout.DeleteSessionsByUser(r.Context(), id.UserID); err != nil {
		h.ew.Write(w, r, err)
		return
	}

	if err := httpx.WriteJSON(w, http.StatusNoContent, nil); err != nil {
		h.ew.Write(w, r, err)
	}
}
