package core_server

import (
	"fmt"
	"net/http"

	core_middleware "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/transport/http/middleware"
)

// APIVersion is the version segment of the API path, such as v1.
type APIVersion string

// ToString returns the version without its APIVersion type, for building paths.
func (v APIVersion) ToString() string {
	return string(v)
}

const (
	APIVersionV1 APIVersion = "v1"
	APIVersionV2 APIVersion = "v2"
	APIVersionV3 APIVersion = "v3"
)

// APIRouter registers routes under one API version and applies its middlewares
// to them.
type APIRouter struct {
	mux         *http.ServeMux
	APIVersion  APIVersion
	Middlewares []core_middleware.Middleware
}

// NewAPIRouter returns an empty router for apiVersion.
func NewAPIRouter(
	apiVersion APIVersion,
) *APIRouter {
	return &APIRouter{
		mux:        http.NewServeMux(),
		APIVersion: apiVersion,
	}
}

// RegisterRoutes mounts each route on the router's mux with its middlewares
// applied. It panics when a route or its handler is nil.
func (r *APIRouter) RegisterRoutes(routes ...*Route) {
	for _, route := range routes {
		if route == nil || route.Handler == nil {
			panic("cannot register a new route or handler")
		}

		path := fmt.Sprintf("%s %s", route.Method, route.Path)

		handler := core_middleware.ChainMiddleware(
			http.HandlerFunc(route.Handler),
			r.Middlewares...,
		)
		r.mux.Handle(
			path,
			handler,
		)
	}
}
