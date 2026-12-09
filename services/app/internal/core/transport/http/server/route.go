package core_server

import (
	"net/http"
)

type Route struct {
	Handler func(w http.ResponseWriter, r *http.Request)
	Method  string
	Path    string
}
