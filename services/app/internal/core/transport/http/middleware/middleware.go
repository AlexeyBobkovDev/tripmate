package core_middleware

import (
	"net/http"
	"slices"
)

type Middleware func(http.Handler) http.Handler

func ChainMiddleware(handler http.Handler, middlewares ...Middleware) http.Handler {
	if len(middlewares) == 0 {
		return handler
	}
	for i := range slices.Backward(middlewares) {
		handler = middlewares[i](handler)
	}

	return handler
}
