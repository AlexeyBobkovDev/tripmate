package core_http_response

// ErrorResponse is the JSON body returned for failed requests: the full error
// text and a short human-readable message.
type ErrorResponse struct {
	Error   string `json:"error"       example:"full error text"`
	Message string `json:"message"     example:"short human-readable message"`
}
