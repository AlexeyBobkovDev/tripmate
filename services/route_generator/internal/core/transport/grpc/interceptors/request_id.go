package core_interceptor

import (
	"context"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

// RequestIDInterceptor preserves the incoming metadata and sets a newly
// generated X-Request-ID on it, replacing any client-supplied value.
func RequestIDInterceptor() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		requestID := uuid.NewString()

		ctxMd, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			ctxMd = metadata.New(map[string]string{})
		}

		ctxMd = ctxMd.Copy()
		ctxMd.Delete("X-Request-ID")
		ctxMd.Append("X-Request-ID", requestID)

		ctx = metadata.NewIncomingContext(ctx, ctxMd)

		return handler(ctx, req)
	}
}
