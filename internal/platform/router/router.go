package router

import (
	"net/http"
	"slices"
	"strings"

	"github.com/sohan-14/auth-system-go/internal/platform/middleware"
)

// probeMethods are the methods tried when deciding between 404 and 405.
var probeMethods = []string{
	http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut,
	http.MethodPatch, http.MethodDelete, http.MethodOptions,
}

// Router registers routes under a path prefix with a middleware stack.
type Router struct {
	mux        *http.ServeMux
	prefix     string
	mws        []middleware.Middleware
	notFound   http.Handler // set on the root only
	notAllowed http.Handler // set on the root only
}

// New creates a root router.
// notFound serves unmatched paths
func New(notFound, notAllowed http.Handler) *Router {
	if notFound == nil {
		notFound = http.NotFoundHandler()
	}
	if notAllowed == nil {
		notAllowed = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		})
	}
	return &Router{
		mux:        http.NewServeMux(),
		notFound:   notFound,
		notAllowed: notAllowed,
	}
}

// Group returns a child router. Its routes get prefix prepended and run
// through the parent's middleware first, then mws.
func (r *Router) Group(prefix string, mws ...middleware.Middleware) *Router {
	return &Router{
		mux:    r.mux,
		prefix: r.prefix + strings.TrimRight(prefix, "/"),
		mws:    append(slices.Clip(r.mws), mws...),
	}
}

// Handle registers h for a pattern like "GET /users/{id}" (method optional,
// path must start with "/"), applying this group's prefix and middleware.
func (r *Router) Handle(pattern string, h http.Handler) {
	r.mux.Handle(r.join(pattern), middleware.Chain(h, r.mws...))
}

// HandleFunc is Handle for a handler function.
func (r *Router) HandleFunc(pattern string, fn http.HandlerFunc) {
	r.Handle(pattern, fn)
}

// ServeHTTP implements http.Handler.
func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	// An empty pattern means no route matched (404 or 405).
	if _, pattern := r.mux.Handler(req); pattern != "" {
		r.mux.ServeHTTP(w, req) // serve through the mux so path values are set
		return
	}

	if allow := r.allowedMethods(req); len(allow) > 0 {
		w.Header().Set("Allow", strings.Join(allow, ", "))
		r.notAllowed.ServeHTTP(w, req)
		return
	}

	r.notFound.ServeHTTP(w, req)
}

// allowedMethods lists the methods that would match req's path.
func (r *Router) allowedMethods(req *http.Request) []string {
	var allowed []string
	probe := *req // only Method changes; the mux reads Method, Host and URL
	for _, m := range probeMethods {
		probe.Method = m
		if _, pattern := r.mux.Handler(&probe); pattern != "" {
			allowed = append(allowed, m)
		}
	}
	return allowed
}

// join inserts the prefix after the optional method: "GET /x" -> "GET /v1/x".
func (r *Router) join(pattern string) string {
	if method, path, ok := strings.Cut(pattern, " "); ok {
		return method + " " + r.prefix + path
	}
	return r.prefix + pattern
}
