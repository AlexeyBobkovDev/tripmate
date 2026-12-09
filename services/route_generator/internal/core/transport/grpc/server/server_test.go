package core_server

import (
	"context"
	"net"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"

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

func freeAddr(t *testing.T) string {
	t.Helper()

	var listenConfig net.ListenConfig

	listener, err := listenConfig.Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	addr := listener.Addr().String()
	require.NoError(t, listener.Close())

	return addr
}

func TestNewConfig(t *testing.T) {
	t.Run("reads the address", func(t *testing.T) {
		t.Setenv("ROUTE_GENERATOR_SERVER_ADDR", ":9090")

		config, err := NewConfig()

		require.NoError(t, err)
		require.Equal(t, ":9090", config.Addr)
	})

	t.Run("missing address fails", func(t *testing.T) {
		require.NoError(t, os.Unsetenv("ROUTE_GENERATOR_SERVER_ADDR"))

		config, err := NewConfig()

		require.Error(t, err)
		require.Equal(t, Config{}, config)
	})
}

func TestNewConfigMust(t *testing.T) {
	t.Run("returns config when valid", func(t *testing.T) {
		t.Setenv("ROUTE_GENERATOR_SERVER_ADDR", ":9090")

		require.Equal(t, ":9090", NewConfigMust().Addr)
	})

	t.Run("panics when invalid", func(t *testing.T) {
		require.NoError(t, os.Unsetenv("ROUTE_GENERATOR_SERVER_ADDR"))

		require.Panics(t, func() {
			NewConfigMust()
		})
	})
}

func TestNewGRPCServer(t *testing.T) {
	logger := newTestLogger(t)
	first := func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		return handler(ctx, req)
	}
	second := func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		return handler(ctx, req)
	}

	server := NewGRPCServer(Config{Addr: ":0"}, logger, first, second)

	require.NotNil(t, server)
	require.NotNil(t, server.Server)
	require.Equal(t, Config{Addr: ":0"}, server.config)
	require.Same(t, logger, server.logger)
	require.NotNil(t, server.Interceptors)
	require.Len(t, *server.Interceptors, 2)
}

func TestGRPCServer_RegisterHealth(t *testing.T) {
	logger := newTestLogger(t)
	server := NewGRPCServer(Config{Addr: freeAddr(t)}, logger)

	require.NotPanics(t, server.RegisterHealth)
}

func TestGRPCServer_Run(t *testing.T) {
	t.Run("invalid address fails to listen", func(t *testing.T) {
		logger := newTestLogger(t)
		server := NewGRPCServer(Config{Addr: "not a valid address"}, logger)

		err := server.Run(context.Background())

		require.Error(t, err)
		require.ErrorContains(t, err, "listen on tcp address")
	})

	t.Run("a stopped server reports an unexpected stop", func(t *testing.T) {
		logger := newTestLogger(t)
		server := NewGRPCServer(Config{Addr: freeAddr(t)}, logger)
		server.Stop()

		err := server.Run(context.Background())

		require.Error(t, err)
		require.ErrorContains(t, err, "grpc server stopped unexpectedly")
	})

	t.Run("serves until the context is canceled", func(t *testing.T) {
		logger := newTestLogger(t)
		addr := freeAddr(t)
		server := NewGRPCServer(Config{Addr: addr}, logger)
		server.RegisterHealth()

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		done := make(chan error, 1)
		go func() {
			done <- server.Run(ctx)
		}()

		conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
		require.NoError(t, err)
		defer func() { _ = conn.Close() }()

		client := healthpb.NewHealthClient(conn)
		require.Eventually(t, func() bool {
			select {
			case err := <-done:
				t.Fatalf("server stopped before becoming ready: %v", err)
			default:
			}

			checkCtx, checkCancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
			defer checkCancel()

			response, err := client.Check(checkCtx, &healthpb.HealthCheckRequest{})
			return err == nil && response.GetStatus() == healthpb.HealthCheckResponse_SERVING
		}, 5*time.Second, 20*time.Millisecond)

		cancel()

		select {
		case err := <-done:
			require.NoError(t, err)
		case <-time.After(5 * time.Second):
			t.Fatal("server did not stop after context cancellation")
		}
	})
}
