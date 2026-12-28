package core_interceptor

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	route_generator_api_v1 "github.com/AlexeyBobkovDev/tripmate/contracts/gen/go/tripmate/route_generator/api/v1"
	route_generator_common_v1 "github.com/AlexeyBobkovDev/tripmate/contracts/gen/go/tripmate/route_generator/common/v1"
	core_logger "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/logger"
)

func newTestLogger(t *testing.T) *core_logger.Logger {
	t.Helper()

	logger, err := core_logger.NewLogger(core_logger.Config{Level: "DEBUG", Folder: t.TempDir()})
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, logger.Close())
	})

	return logger
}

func unaryInfo() *grpc.UnaryServerInfo {
	return &grpc.UnaryServerInfo{FullMethod: "/test"}
}

func TestLoggerInterceptor(t *testing.T) {
	logger := newTestLogger(t)
	interceptor := LoggerInterceptor(logger)
	request := "request"

	var received any
	handler := func(ctx context.Context, req any) (any, error) {
		received = req
		require.Same(t, logger, core_logger.FromContext(ctx))
		return "response", nil
	}

	response, err := interceptor(context.Background(), request, unaryInfo(), handler)

	require.NoError(t, err)
	require.Equal(t, "response", response)
	require.Equal(t, request, received)
}

func TestRequestIDInterceptor(t *testing.T) {
	interceptor := RequestIDInterceptor()
	requestIDs := make([]string, 0, 2)

	handler := func(ctx context.Context, req any) (any, error) {
		md, ok := metadata.FromIncomingContext(ctx)
		require.True(t, ok)

		values := md.Get("X-Request-ID")
		require.Len(t, values, 1)
		_, err := uuid.Parse(values[0])
		require.NoError(t, err)

		requestIDs = append(requestIDs, values[0])
		return req, nil
	}

	for range 2 {
		_, err := interceptor(context.Background(), "request", unaryInfo(), handler)
		require.NoError(t, err)
	}

	require.Len(t, requestIDs, 2)
	require.NotEqual(t, requestIDs[0], requestIDs[1], "each request must receive a unique request ID")
}

// The interceptor only needs to add a request ID; replacing the metadata drops
// every client header (authorization, trace propagation, custom metadata).
func TestRequestIDInterceptor_PreservesIncomingMetadata(t *testing.T) {
	interceptor := RequestIDInterceptor()
	ctx := metadata.NewIncomingContext(context.Background(), metadata.Pairs(
		"authorization", "Bearer token",
		"x-custom", "value",
	))

	handler := func(ctx context.Context, req any) (any, error) {
		md, ok := metadata.FromIncomingContext(ctx)
		require.True(t, ok)
		require.Equal(t, []string{"Bearer token"}, md.Get("authorization"))
		require.Equal(t, []string{"value"}, md.Get("x-custom"))
		require.Len(t, md.Get("X-Request-ID"), 1)
		return req, nil
	}

	response, err := interceptor(ctx, "request", unaryInfo(), handler)

	require.NoError(t, err)
	require.Equal(t, "request", response)
}

func TestTraceInterceptor(t *testing.T) {
	logger := newTestLogger(t)
	interceptor := TraceInterceptor()

	withRequestID := func(ctx context.Context, requestID string) context.Context {
		return metadata.NewIncomingContext(ctx, metadata.Pairs("X-Request-ID", requestID))
	}

	t.Run("passes the response through and calls the handler", func(t *testing.T) {
		ctx := core_logger.ToContext(context.Background(), logger)
		ctx = withRequestID(ctx, "request-id")

		called := false
		handler := func(ctx context.Context, req any) (any, error) {
			called = true
			return "response", nil
		}

		response, err := interceptor(ctx, "request", unaryInfo(), handler)

		require.NoError(t, err)
		require.Equal(t, "response", response)
		require.True(t, called)
	})

	t.Run("propagates the handler error", func(t *testing.T) {
		ctx := core_logger.ToContext(context.Background(), logger)
		ctx = withRequestID(ctx, "request-id")
		handlerErr := errors.New("handler failed")

		response, err := interceptor(ctx, "request", unaryInfo(), func(ctx context.Context, req any) (any, error) {
			return nil, handlerErr
		})

		require.ErrorIs(t, err, handlerErr)
		require.Nil(t, response)
	})

	t.Run("fails without incoming metadata", func(t *testing.T) {
		ctx := core_logger.ToContext(context.Background(), logger)

		response, err := interceptor(ctx, "request", unaryInfo(), func(ctx context.Context, req any) (any, error) {
			t.Fatal("handler must not be called")
			return nil, nil
		})

		require.Nil(t, response)
		require.Equal(t, codes.Internal, status.Code(err))
		require.ErrorContains(t, err, "failed to retrieve metadata from context")
	})

	t.Run("fails without a request ID", func(t *testing.T) {
		ctx := core_logger.ToContext(context.Background(), logger)
		ctx = metadata.NewIncomingContext(ctx, metadata.Pairs("Other", "value"))

		response, err := interceptor(ctx, "request", unaryInfo(), func(ctx context.Context, req any) (any, error) {
			t.Fatal("handler must not be called")
			return nil, nil
		})

		require.Nil(t, response)
		require.Equal(t, codes.Internal, status.Code(err))
		require.ErrorContains(t, err, "failed to retrieve X-Request-ID from metadata")
	})

	t.Run("fails with multiple request IDs", func(t *testing.T) {
		ctx := core_logger.ToContext(context.Background(), logger)
		ctx = metadata.NewIncomingContext(ctx, metadata.Pairs("X-Request-ID", "one", "X-Request-ID", "two"))

		response, err := interceptor(ctx, "request", unaryInfo(), func(ctx context.Context, req any) (any, error) {
			t.Fatal("handler must not be called")
			return nil, nil
		})

		require.Nil(t, response)
		require.Equal(t, codes.Internal, status.Code(err))
		require.ErrorContains(t, err, "multiple X-Request-ID keys")
	})
}

func TestValidationInterceptor(t *testing.T) {
	interceptor := Validation()

	validRequest := func() *route_generator_api_v1.GenerateRouteRequest {
		moment := timestamppb.New(time.Date(2030, time.May, 10, 9, 0, 0, 0, time.UTC))
		return &route_generator_api_v1.GenerateRouteRequest{
			Name:             "Trip",
			PlanningArea:     "Moscow",
			StartCoordinates: &route_generator_common_v1.Coordinates{Latitude: 55.7539, Longitude: 37.6208},
			StartDate:        moment,
			EndDate:          moment,
			DailySchedule: &route_generator_common_v1.DailySchedule{
				StartTime: moment,
				EndTime:   timestamppb.New(time.Date(2030, time.May, 10, 18, 0, 0, 0, time.UTC)),
			},
			Budget:    &route_generator_common_v1.Money{AmountMinorUnits: 1500000, Currency: "RUB"},
			Interests: []route_generator_api_v1.Interest{route_generator_api_v1.Interest_INTEREST_HISTORY},
			TimeZone:  "Europe/Moscow",
		}
	}

	t.Run("rejects a request that is not a protobuf message", func(t *testing.T) {
		response, err := interceptor(context.Background(), "request", unaryInfo(), func(ctx context.Context, req any) (any, error) {
			t.Fatal("handler must not be called")
			return nil, nil
		})

		require.Nil(t, response)
		require.Equal(t, codes.InvalidArgument, status.Code(err))
		require.Equal(t, "request is not a protobuf message", status.Convert(err).Message())
	})

	t.Run("rejects an invalid request before calling the handler", func(t *testing.T) {
		response, err := interceptor(context.Background(), &route_generator_api_v1.GenerateRouteRequest{}, unaryInfo(), func(ctx context.Context, req any) (any, error) {
			t.Fatal("handler must not be called")
			return nil, nil
		})

		require.Nil(t, response)
		require.Equal(t, codes.InvalidArgument, status.Code(err))
		require.Contains(t, status.Convert(err).Message(), "invalid request")
	})

	t.Run("passes a valid request and response through", func(t *testing.T) {
		request := validRequest()

		response, err := interceptor(context.Background(), request, unaryInfo(), func(ctx context.Context, req any) (any, error) {
			require.Same(t, request, req)
			return request, nil
		})

		require.NoError(t, err)
		require.Same(t, request, response)
	})

	t.Run("propagates the handler error", func(t *testing.T) {
		handlerErr := status.Error(codes.NotFound, "not found")

		response, err := interceptor(context.Background(), validRequest(), unaryInfo(), func(ctx context.Context, req any) (any, error) {
			return nil, handlerErr
		})

		require.Nil(t, response)
		require.Equal(t, handlerErr, err)
	})

	t.Run("rejects a response that is not a protobuf message", func(t *testing.T) {
		response, err := interceptor(context.Background(), validRequest(), unaryInfo(), func(ctx context.Context, req any) (any, error) {
			return "response", nil
		})

		require.Nil(t, response)
		require.Equal(t, codes.Internal, status.Code(err))
		require.Equal(t, "unknown response is not a proto message", status.Convert(err).Message())
	})

	t.Run("rejects an invalid response", func(t *testing.T) {
		response, err := interceptor(context.Background(), validRequest(), unaryInfo(), func(ctx context.Context, req any) (any, error) {
			return &route_generator_api_v1.GenerateRouteRequest{}, nil
		})

		require.Nil(t, response)
		require.Equal(t, codes.Internal, status.Code(err))
		require.Contains(t, status.Convert(err).Message(), "validate response")
	})
}

func TestRecoveryInterceptor(t *testing.T) {
	logger := newTestLogger(t)
	interceptor := RecoveryInterceptor()

	t.Run("passes a successful response through", func(t *testing.T) {
		ctx := core_logger.ToContext(context.Background(), logger)

		response, err := interceptor(ctx, "request", unaryInfo(), func(ctx context.Context, req any) (any, error) {
			return "response", nil
		})

		require.NoError(t, err)
		require.Equal(t, "response", response)
	})

	t.Run("converts a panic into an internal error", func(t *testing.T) {
		ctx := core_logger.ToContext(context.Background(), logger)

		response, err := interceptor(ctx, "request", unaryInfo(), func(ctx context.Context, req any) (any, error) {
			panic("boom")
		})

		require.Nil(t, response)
		require.Equal(t, codes.Internal, status.Code(err))
		require.Equal(t, "internal server error", status.Convert(err).Message())
	})

	t.Run("does not swallow handler errors", func(t *testing.T) {
		ctx := core_logger.ToContext(context.Background(), logger)
		handlerErr := status.Error(codes.InvalidArgument, "bad request")

		response, err := interceptor(ctx, "request", unaryInfo(), func(ctx context.Context, req any) (any, error) {
			return nil, handlerErr
		})

		require.Nil(t, response)
		require.Equal(t, codes.InvalidArgument, status.Code(err))
	})
}
