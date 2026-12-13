package grpc_interceptors

import (
	"context"

	"buf.build/go/protovalidate"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

// Validation returns a unary client interceptor that validates proto requests
// before sending them and replies after receiving them. It returns
// codes.InvalidArgument for an invalid request and codes.Internal for a failed
// call or an invalid reply.
func Validation() grpc.UnaryClientInterceptor {
	return func(
		ctx context.Context,
		method string,
		req, reply any,
		cc *grpc.ClientConn,
		invoker grpc.UnaryInvoker,
		opts ...grpc.CallOption,
	) error {
		reqMessage, ok := req.(proto.Message)
		if !ok {
			return status.Error(codes.InvalidArgument, "request is not a proto.Message")
		}
		if err := protovalidate.Validate(reqMessage); err != nil {
			return status.Errorf(codes.InvalidArgument, "validate request before sending to route_generator: %v", err)
		}

		if err := invoker(ctx, method, req, reply, cc, opts...); err != nil {
			return status.Errorf(codes.Internal, "generate route: %v", err)
		}

		replyMessage, ok := reply.(proto.Message)
		if !ok {
			return status.Error(codes.Internal, "reply is not a proto.Message")
		}

		if err := protovalidate.Validate(replyMessage); err != nil {
			return status.Errorf(codes.Internal, "validate reply: %v", err)
		}

		return nil
	}
}
