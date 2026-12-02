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

	user, session, err := h.login.GetByEmail(r.Context(), usecase.LoginInput{
		Email:    req.Email,
		Password: req.Password,
		Device:   h.device(r),
	})
	if err != nil {
		h.ew.Write(w, r, err)
		return
	}

	if err := httpx.WriteJSON(w, http.StatusOK, loginResponse{
		userResponse: userResponse{
			ID:            user.ID.String(),
			Email:         user.Email,
			EmailVerified: user.EmailVerified,
			CreatedAt:     user.CreatedAt,
			UpdatedAt:     user.UpdatedAt,
		},
		sessionResponse: sessionResponse{
			ID:        session.ID.String(),
			Token:     session.Token,
			UserID:    session.UserID.String(),
			CreatedAt: session.CreatedAt,
			ExpiresAt: session.ExpiresAt,
		},
	}); err != nil {
		h.ew.Write(w, r, err)
	}
}
