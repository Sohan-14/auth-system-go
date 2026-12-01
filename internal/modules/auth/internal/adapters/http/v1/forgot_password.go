package v1

import (
	"net/http"

	"github.com/sohan-14/auth-system-go/internal/platform/httpx"
)

type forgotPasswordReq struct {
	Email string `json:"email"`
}

// ForgotPassword /auth/forgot-password send the reset password verification code to mail
func (h *Handler) ForgotPassword(w http.ResponseWriter, r *http.Request) {
	var req forgotPasswordReq
	if err := httpx.DecodeJSON(r, &req); err != nil {
		h.ew.Write(w, r, err)
		return
	}

	if err := h.forgotPassword.SendForgotPasswordCode(r.Context(), req.Email); err != nil {
		h.ew.Write(w, r, err)
		return
	}

	if err := httpx.WriteJSON(w, http.StatusNoContent, nil); err != nil {
		h.ew.Write(w, r, err)
	}
}
