package v1

import "github.com/sohan-14/auth-system-go/internal/platform/router"

// Routes registers the v1 endpoints; r (router) supplies the version prefix.
func (h *Handler) Routes(public, protected *router.Router) {
	// public routes
	public.HandleFunc("POST /register", h.Register)
	public.HandleFunc("POST /login", h.Login)

	// protected routes
	protected.HandleFunc("GET /me", h.Me)
	protected.HandleFunc("POST /logout", h.Logout)
	protected.HandleFunc("POST /logout-all", h.LogoutAll)
	protected.HandleFunc("POST /change-password", h.ChangePassword)
}
