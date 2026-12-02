package v1

import (
	"net/http"

	"github.com/sohan-14/auth-system-go/internal/modules/auth/internal/usecase"
	"github.com/sohan-14/auth-system-go/internal/platform/httpx"
)

type registerRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Register handles POST /auth/register. It only decodes and maps
func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		h.ew.Write(w, r, err)
		return
	}

	user, session, err := h.register.Create(r.Context(), usecase.RegisterInput{
		Email:    req.Email,
		Password: req.Password,
		Device:   h.device(r),
	})

	if err != nil {
		h.ew.Write(w, r, err)
		return
	}

	if err := httpx.WriteJSON(w, http.StatusCreated, registerResponse{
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
