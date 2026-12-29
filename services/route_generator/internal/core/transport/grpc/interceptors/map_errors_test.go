package core_interceptor

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	core_errors "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/errors"
)

func TestMapErrorsInterceptor(t *testing.T) {
	interceptor := MapErrors()

	run := func(t *testing.T, handlerErr error) (any, error) {
		t.Helper()

		return interceptor(context.Background(), "request", unaryInfo(), func(ctx context.Context, req any) (any, error) {
			if handlerErr != nil {
				return nil, handlerErr
			}
			return "response", nil
		})
	}

	t.Run("passes a successful response through", func(t *testing.T) {
		response, err := run(t, nil)

		require.NoError(t, err)
		require.Equal(t, "response", response)
	})

	t.Run("leaves an existing status error unchanged", func(t *testing.T) {
		handlerErr := status.Error(codes.PermissionDenied, "denied")

		response, err := run(t, handlerErr)

		require.Equal(t, handlerErr, err)
		require.Nil(t, response)
	})

	t.Run("maps wrapped sentinel errors", func(t *testing.T) {
		tests := []struct {
			err  error
			name string
			code codes.Code
		}{
			{
				name: "bad request",
				err:  fmt.Errorf("wrapped: %w", core_errors.ErrBadRequest),
				code: codes.InvalidArgument,
			},
			{
				name: "not found",
				err:  fmt.Errorf("wrapped: %w", core_errors.ErrNotFound),
				code: codes.NotFound,
			},
			{
				name: "conflict",
				err:  fmt.Errorf("wrapped: %w", core_errors.ErrConflict),
				code: codes.AlreadyExists,
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				response, err := run(t, tt.err)

				require.Nil(t, response)
				require.Equal(t, tt.code, status.Code(err))
				require.Equal(t, tt.err.Error(), status.Convert(err).Message())
			})
		}
	})

	t.Run("maps wrapped coded errors by category", func(t *testing.T) {
		tests := []struct {
			name     string
			category core_errors.Category
			code     codes.Code
		}{
			{
				name:     "bad request",
				category: core_errors.CategoryBadRequest,
				code:     codes.InvalidArgument,
			},
			{
				name:     "not found",
				category: core_errors.CategoryNotFound,
				code:     codes.NotFound,
			},
			{
				name:     "conflict",
				category: core_errors.CategoryConflict,
				code:     codes.AlreadyExists,
			},
			{
				name:     "database",
				category: core_errors.CategoryDatabase,
				code:     codes.Internal,
			},
			{
				name:     "unknown category",
				category: core_errors.Category(255),
				code:     codes.Internal,
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				wrapped := fmt.Errorf("wrapped: %w", core_errors.NewError(errors.New("coded failure"), tt.category))

				response, err := run(t, wrapped)

				require.Nil(t, response)
				require.Equal(t, tt.code, status.Code(err))
				require.Equal(t, wrapped.Error(), status.Convert(err).Message())
			})
		}
	})

	t.Run("maps an unknown plain error to Internal without leaking details", func(t *testing.T) {
		response, err := run(t, errors.New("database password is hunter2"))

		require.Nil(t, response)
		require.Equal(t, codes.Internal, status.Code(err))
		require.Equal(t, "an unexpected error occurred", status.Convert(err).Message())
		require.NotContains(t, err.Error(), "hunter2")
	})
}
