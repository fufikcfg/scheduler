package server

import (
	"net/http"

	"github.com/fufikcfg/scheduler/internal/transport/http/middleware"
)

type Route struct {
	Version    string
	Method     string
	Path       string
	Module     http.HandlerFunc
	Public     bool
	Middleware []middleware.Middleware
}
