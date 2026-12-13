package core_interceptor

import (
	"context"

	"buf.build/go/protovalidate"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

// Validation validates the request message with protovalidate before calling the
// handler and the response message afterwards. It returns InvalidArgument for an
// invalid request and Internal for a non-protobuf or invalid response.
func Validation() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		message, ok := req.(proto.Message)
		if !ok {
			return nil, status.Error(
				codes.InvalidArgument,
				"request is not a protobuf message",
			)
		}

		if err := protovalidate.Validate(message); err != nil {
			return nil, status.Errorf(
				codes.InvalidArgument,
				"invalid request: %v",
				err,
			)
		}

		response, err := handler(ctx, req)
		if err != nil {
			return nil, err
		}

		responseMessage, ok := response.(proto.Message)
		if !ok {
			return nil, status.Error(codes.Internal, "unknown response is not a proto message")
		}

		if err := protovalidate.Validate(responseMessage); err != nil {
			return nil, status.Errorf(codes.Internal, "validate response: %v", err)
		}

		return response, nil
	}
}
