package core_server

import (
	"net/http"
)

// Route describes one HTTP endpoint: its method, path, and handler.
type Route struct {
	Handler func(w http.ResponseWriter, r *http.Request)
	Method  string
	Path    string
}
