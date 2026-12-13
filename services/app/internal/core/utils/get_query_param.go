package core_utils

import "net/http"

// GetQueryParam returns the named query parameter, or an empty string when it
// is absent.
func GetQueryParam(r *http.Request, name string) string {
	return r.URL.Query().Get(name)
}
