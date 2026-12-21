package core_server

import (
	"context"
	"fmt"
	"net"
	"sync"

	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"

	core_logger "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/logger"
)

// GRPCServer wraps grpc.Server with its logger, interceptors and listen
// configuration.
type GRPCServer struct {
	*grpc.Server
	logger *core_logger.Logger
	// Interceptors is the ordered unary interceptor chain; it is exported for
	// tests to inspect.
	Interceptors *[]grpc.UnaryServerInterceptor
	config       Config
}

// Run listens on the configured address and serves until ctx is canceled, then
// stops gracefully. It returns an error when the listener cannot be created or
// the server fails.
func (s *GRPCServer) Run(ctx context.Context) error {
	var lc net.ListenConfig
	listener, err := lc.Listen(ctx, "tcp", s.config.Addr)
	if err != nil {
		return fmt.Errorf("listen on tcp address %s: %w", s.config.Addr, err)
	}

	server := s.Server

	errCh := make(chan error, 1)
	var wg sync.WaitGroup

	wg.Go(func() {
		s.logger.Debug("start gRPC server", zap.String("addr", s.config.Addr))
		if err := server.Serve(listener); err != nil {
			s.logger.Debug("failed to start gRPC server", zap.Error(err))
			errCh <- err
		}
	})

	select {
	case <-ctx.Done():
		server.GracefulStop()

		wg.Wait()

		s.logger.Debug("server stopped correctly")
	case err := <-errCh:
		wg.Wait()
		s.logger.Error("gRPC server stopped unexpectedly", zap.Error(err))
		return fmt.Errorf("grpc server stopped unexpectedly: %w", err)
	}

	return nil
}

// RegisterHealth registers the standard gRPC health service reporting SERVING.
func (s *GRPCServer) RegisterHealth() {
	healthServer := health.NewServer()
	healthServer.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)
	healthpb.RegisterHealthServer(s, healthServer)
}

// NewGRPCServer builds a gRPC server with the given unary interceptors chained in
// order.
func NewGRPCServer(
	config Config,
	logger *core_logger.Logger,
	interceptors ...grpc.UnaryServerInterceptor,
) *GRPCServer {
	return &GRPCServer{
		Server: grpc.NewServer(
			grpc.ChainUnaryInterceptor(interceptors...),
		),
		config:       config,
		logger:       logger,
		Interceptors: &interceptors,
	}
}
