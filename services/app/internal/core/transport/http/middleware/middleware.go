package core_middleware

import (
	"net/http"
	"slices"
)

// Middleware wraps an HTTP handler with additional behavior.
type Middleware func(http.Handler) http.Handler

// ChainMiddleware applies middlewares around handler so that the first
// middleware is the outermost. It returns handler unchanged when no
// middlewares are given.
func ChainMiddleware(handler http.Handler, middlewares ...Middleware) http.Handler {
	if len(middlewares) == 0 {
		return handler
	}
	for i := range slices.Backward(middlewares) {
		handler = middlewares[i](handler)
	}

	return handler
}
