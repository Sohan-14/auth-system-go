package v1

import "github.com/sohan-14/auth-system-go/internal/platform/router"

// Routes registers the v1 endpoints; r (router) supplies the version prefix.
func (h *Handler) Routes(public, authenticated, verified *router.Router) {
	// public routes
	public.HandleFunc("POST /register", h.Register)
	public.HandleFunc("POST /login", h.Login)
	public.HandleFunc("POST /forgot-password", h.ForgotPassword)
	public.HandleFunc("POST /reset-password", h.ResetPassword)

	// authenticated routes
	authenticated.HandleFunc("GET /me", h.Me)
	authenticated.HandleFunc("POST /logout", h.Logout)
	authenticated.HandleFunc("POST /logout-all", h.LogoutAll)
	authenticated.HandleFunc("POST /verify-email", h.VerifyEmail)
	authenticated.HandleFunc("POST /verify-email/resend", h.ResendVerification)
	authenticated.HandleFunc("GET /sessions", h.ListSessions)
	authenticated.HandleFunc("DELETE /sessions/{id}", h.RevokeSession)
	authenticated.HandleFunc("POST /delete-account", h.DeleteAccount)

	// verified routes
	verified.HandleFunc("POST /change-password", h.ChangePassword)

}
