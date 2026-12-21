package core_errors

import "errors"

// Transport-level sentinels shared by every feature. Each is a CodedError, so
// HTTPResponseHandler can map it to an HTTP status.
var (
	errInvalidArgument = errors.New("invalid argument: request is malformed or missing required fields")
	ErrInvalidArgument = NewError(errInvalidArgument, CategoryBadRequest)
	errNotFound        = errors.New("not found: requested resource does not exist")
	ErrNotFound        = NewError(errNotFound, CategoryNotFound)
	errConflict        = errors.New("conflict: resource already exists or was modified concurrently")
	ErrConflict        = NewError(errConflict, CategoryConflict)
	errBadRequest      = errors.New("bad request: request parameters are invalid")
	ErrBadRequest      = NewError(errBadRequest, CategoryBadRequest)
)
