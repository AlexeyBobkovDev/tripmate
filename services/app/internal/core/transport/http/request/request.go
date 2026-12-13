package core_http_request

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/go-playground/validator/v10"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/errors"
)

type validatable interface {
	Validate() error
}

var requestValidator = validator.New(validator.WithRequiredStructEnabled())

// Validate runs struct-tag validation on obj and then its Validate method, if
// it implements one. It returns an error wrapping ErrInvalidArgument when
// either check fails.
func Validate(obj any) error {
	if err := requestValidator.Struct(obj); err != nil {
		return fmt.Errorf("%w: validate request: %w", core_errors.ErrInvalidArgument, err)
	}

	if v, ok := obj.(validatable); ok {
		if err := v.Validate(); err != nil {
			return fmt.Errorf("%w: validate request: %w", core_errors.ErrInvalidArgument, err)
		}
	}

	return nil
}

// DecodeAndValidate decodes the JSON request body into dest and validates it.
// It returns an error wrapping ErrInvalidArgument when the body is malformed or
// invalid.
func DecodeAndValidate(req *http.Request, dest any) error {
	if err := json.NewDecoder(req.Body).Decode(dest); err != nil {
		return fmt.Errorf("%w: decode request body: %w", core_errors.ErrInvalidArgument, err)
	}

	return Validate(dest)
}
