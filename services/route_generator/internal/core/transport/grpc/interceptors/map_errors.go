package core_interceptor

import (
	"context"
	"errors"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/errors"
)

// MapErrors converts handler errors into gRPC status errors. Errors that are
// already status errors pass through unchanged; known sentinel errors and
// *core_errors.CodedError values map by category, and anything else becomes
// Internal with a generic message so internal details are not leaked.
func MapErrors() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		resp, err := handler(ctx, req)

		if _, ok := status.FromError(err); ok {
			return resp, err
		}

		var statusCode codes.Code

		switch {
		case errors.Is(err, core_errors.ErrBadRequest):
			statusCode = codes.InvalidArgument
		case errors.Is(err, core_errors.ErrNotFound):
			statusCode = codes.NotFound
		case errors.Is(err, core_errors.ErrConflict):
			statusCode = codes.AlreadyExists
		default:
			var codedError *core_errors.CodedError
			if !errors.As(err, &codedError) {
				return resp, status.Error(
					codes.Internal,
					"an unexpected error occurred",
				)
			}
			switch codedError.Category {
			case core_errors.CategoryBadRequest:
				statusCode = codes.InvalidArgument
			case core_errors.CategoryNotFound:
				statusCode = codes.NotFound
			case core_errors.CategoryConflict:
				statusCode = codes.AlreadyExists
			default:
				statusCode = codes.Internal
			}
		}

		return resp, status.Error(statusCode, err.Error())
	}
}
