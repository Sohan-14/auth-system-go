package v1

import (
	"net/http"

	"github.com/sohan-14/auth-system-go/internal/modules/auth/internal/usecase"
	"github.com/sohan-14/auth-system-go/internal/platform/httpx"
)

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Login handles POST /auth/login. It only decodes and maps
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		h.ew.Write(w, r, err)
		return
	}

	user, err := h.login.GetByEmail(r.Context(), usecase.LoginInput{
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		h.ew.Write(w, r, err)
		return
	}

	userSession, err := h.session.Create(r.Context(), user.ID)
	if err != nil {
		h.ew.Write(w, r, err)
	}

	if err := httpx.WriteJSON(w, http.StatusOK, loginResponse{
		userResponse: userResponse{
			ID:        user.ID.String(),
			Email:     user.Email,
			CreatedAt: user.CreatedAt,
			UpdatedAt: user.UpdatedAt,
		},
		sessionResponse: sessionResponse{
			ID:        userSession.ID.String(),
			Token:     userSession.Token,
			UserID:    userSession.UserID.String(),
			CreatedAt: userSession.CreatedAt,
			ExpiresAt: userSession.ExpiresAt,
		},
	}); err != nil {
		h.ew.Write(w, r, err)
	}
}
