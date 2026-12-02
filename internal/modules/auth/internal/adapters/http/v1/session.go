package v1

import (
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/sohan-14/auth-system-go/internal/apperr"
	"github.com/sohan-14/auth-system-go/internal/modules/auth/internal/domain"
	"github.com/sohan-14/auth-system-go/internal/platform/authctx"
	"github.com/sohan-14/auth-system-go/internal/platform/httpx"
)

type sessionItemBody struct {
	ID         string    `json:"id"`
	UserAgent  string    `json:"user_agent,omitempty"`
	IP         string    `json:"ip,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	LastUsedAt time.Time `json:"last_used_at"`
	Current    bool      `json:"current"`
}

// ListSessions handles GET /sessions: the caller's active sessions.
func (h *Handler) ListSessions(w http.ResponseWriter, r *http.Request) {
	id, ok := authctx.From(r.Context())
	if !ok {
		h.ew.Write(w, r, apperr.Internal("list sessions without identity", nil))
		return
	}

	items, err := h.listSessions.Get(r.Context(), id.UserID, id.SessionID)
	if err != nil {
		h.ew.Write(w, r, err)
		return
	}

	body := make([]sessionItemBody, len(items))
	for i, s := range items {
		body[i] = sessionItemBody{
			ID:         s.ID.String(),
			UserAgent:  s.Device.UserAgent,
			IP:         s.Device.IP,
			CreatedAt:  s.CreatedAt,
			LastUsedAt: s.LastUsedAt,
			Current:    s.Current,
		}
	}
	if err := httpx.WriteJSON(w, http.StatusOK, body); err != nil {
		h.ew.Write(w, r, err)
	}
}

// RevokeSession handles DELETE /sessions/{id}.
func (h *Handler) RevokeSession(w http.ResponseWriter, r *http.Request) {
	id, ok := authctx.From(r.Context())
	if !ok {
		h.ew.Write(w, r, apperr.Internal("revoke session without identity", nil))
		return
	}

	sessionID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		h.ew.Write(w, r, domain.ErrSessionNotFound)
		return
	}

	if err := h.revokeSession.Execute(r.Context(), id.UserID, sessionID); err != nil {
		h.ew.Write(w, r, err)
		return
	}
	if err := httpx.WriteJSON(w, http.StatusNoContent, nil); err != nil {
		h.ew.Write(w, r, err)
	}
}
