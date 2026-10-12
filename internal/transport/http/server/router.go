package server

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/fufikcfg/scheduler/internal/transport/http/middleware"
	"github.com/go-chi/chi/v5"
)

type Router struct {
	chi.Router
	prefix      string
	middlewares []middleware.Middleware
	auth        middleware.Middleware
}

func NewRouter(
	prefix string,
	base []middleware.Middleware,
	auth middleware.Middleware,
) *Router {
	return &Router{
		Router:      chi.NewRouter(),
		prefix:      prefix,
		middlewares: base,
		auth:        auth,
	}
}

func (r *Router) RegisterRoutes(routes []Route) {
	for _, route := range routes {
		r.registerSingle(route)
	}
}

func (r *Router) registerSingle(route Route) {
	path := fmt.Sprintf("/%s/%s%s", r.getPrefix(), route.Version, route.Path)

	var middlewares []func(http.Handler) http.Handler
	for _, mw := range r.middlewares {
		middlewares = append(middlewares, mw)
	}
	if !route.Public && r.auth != nil {
		middlewares = append(middlewares, r.auth)
	}
	for _, mw := range route.Middleware {
		middlewares = append(middlewares, mw)
	}

	if len(middlewares) > 0 {
		r.With(middlewares...).Method(route.Method, path, route.Module)
	} else {
		r.Method(route.Method, path, route.Module)
	}
}

func (r *Router) getPrefix() string {
	return strings.ReplaceAll(r.prefix, "/", "")
}
