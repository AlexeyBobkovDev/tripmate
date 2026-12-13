package core_utils

import "net/http"

// GetPathParam returns the named path parameter matched by the router, or an
// empty string when it is absent.
func GetPathParam(r *http.Request, name string) string {
	param := r.PathValue(name)
	return param
}
