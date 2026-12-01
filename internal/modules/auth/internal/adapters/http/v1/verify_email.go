package v1

import (
	"net/http"

	"github.com/sohan-14/auth-system-go/internal/apperr"
	"github.com/sohan-14/auth-system-go/internal/modules/auth/internal/usecase"
	"github.com/sohan-14/auth-system-go/internal/platform/authctx"
	"github.com/sohan-14/auth-system-go/internal/platform/httpx"
)

type verifyEmailRequest struct {
	Code string `json:"code"`
}

// VerifyEmail handles POST /auth/verify-email. It is public: the link may be opened
// on a device where the user is not logged in.
func (h *Handler) VerifyEmail(w http.ResponseWriter, r *http.Request) {
	id, ok := authctx.From(r.Context())
	if !ok {
		h.ew.Write(w, r, apperr.Internal("verify email without identity", nil))
		return
	}

	var req verifyEmailRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		h.ew.Write(w, r, err)
		return
	}

	if err := h.verifyEmail.Verify(r.Context(), usecase.VerifyEmailInput{
		UserID: id.UserID,
		Code:   req.Code,
	}); err != nil {
		h.ew.Write(w, r, err)
		return
	}

	if err := httpx.WriteJSON(w, http.StatusNoContent, nil); err != nil {
		h.ew.Write(w, r, err)
	}
}
