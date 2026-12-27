package core_server

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

// GracefulStop waits for every in-flight RPC to finish, and the RPC handler
// context is not derived from the context passed to Run, so a handler that is
// slow or stuck keeps the process alive forever: Run never returns and the
// signal handler in main stays registered, so a second SIGTERM is swallowed
// too. A graceful drain needs a deadline followed by a forced Stop.
func TestGRPCServer_Run_ShutdownIsBounded(t *testing.T) {
	logger := newTestLogger(t)
	addr := freeAddr(t)

	handlerEntered := make(chan struct{})
	handlerRelease := make(chan struct{})
	var once sync.Once

	blocking := func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		once.Do(func() { close(handlerEntered) })
		<-handlerRelease
		return handler(ctx, req)
	}

	server := NewGRPCServer(Config{Addr: addr}, logger, blocking)
	server.RegisterHealth()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	runDone := make(chan error, 1)
	go func() { runDone <- server.Run(ctx) }()

	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	require.NoError(t, err)
	defer func() { _ = conn.Close() }()

	client := healthpb.NewHealthClient(conn)
	rpcDone := make(chan struct{})
	go func() {
		defer close(rpcDone)
		_, _ = client.Check(context.Background(), &healthpb.HealthCheckRequest{})
	}()

	select {
	case <-handlerEntered:
	case <-time.After(5 * time.Second):
		close(handlerRelease)
		t.Fatal("the RPC handler never started")
	}

	cancel()

	select {
	case <-runDone:
		close(handlerRelease)
		<-rpcDone
	case <-time.After(time.Second):
		close(handlerRelease)
		<-runDone
		<-rpcDone
		t.Fatal("Run did not return within 1s of context cancellation while an RPC handler was still running: graceful shutdown has no deadline and can hang forever")
	}
}
