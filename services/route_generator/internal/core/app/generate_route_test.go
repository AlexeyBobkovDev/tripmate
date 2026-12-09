package core_app

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	core_logger "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/logger"
	"github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/repository/postgres/pool/mocks"
	core_server "github.com/AlexeyBobkovDev/tripmate/services/route_generator/internal/core/transport/grpc/server"
)

func setLoggerEnv(t *testing.T) {
	t.Helper()

	t.Setenv("LOGGER_LEVEL", "DEBUG")
	t.Setenv("LOGGER_FOLDER", t.TempDir())
}

func setUnreachablePostgresEnv(t *testing.T) {
	t.Helper()

	t.Setenv("POSTGRES_USER", "user")
	t.Setenv("POSTGRES_PASSWORD", "pass")
	t.Setenv("POSTGRES_ROUTE_GENERATOR_POSTGRES_HOST", "127.0.0.1")
	t.Setenv("POSTGRES_ROUTE_GENERATOR_POSTGRES_PORT", "1")
	t.Setenv("POSTGRES_DB", "route_generator")
	t.Setenv("POSTGRES_SSLMODE", "disable")
	t.Setenv("POSTGRES_OPTIMEOUT", "1s")
}

func newTestLogger(t *testing.T) *core_logger.Logger {
	t.Helper()

	logger, err := core_logger.NewLogger(core_logger.Config{Level: "DEBUG", Folder: t.TempDir()})
	require.NoError(t, err)

	return logger
}

func TestApplication_Close(t *testing.T) {
	t.Run("nothing to close", func(t *testing.T) {
		app := &Application{}

		require.NoError(t, app.Close())
	})

	t.Run("closes the pool and the logger", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		mockPool := mocks.NewMockPool(ctrl)
		mockPool.EXPECT().Close()

		app := &Application{
			Pool:   mockPool,
			Logger: newTestLogger(t),
		}

		require.NoError(t, app.Close())
	})

	t.Run("returns the logger close error", func(t *testing.T) {
		logger := newTestLogger(t)
		require.NoError(t, logger.Close())

		app := &Application{Logger: logger}

		require.Error(t, app.Close())
	})
}

func TestApplication_Run(t *testing.T) {
	logger := newTestLogger(t)
	t.Cleanup(func() { _ = logger.Close() })
	server := core_server.NewGRPCServer(core_server.Config{Addr: "not a valid address"}, logger)
	app := &Application{Logger: logger, server: server}

	err := app.Run(context.Background())

	require.Error(t, err)
	require.ErrorContains(t, err, "failed to listen tcp port")
}

func TestNewApplication_LoggerFailure(t *testing.T) {
	t.Setenv("LOGGER_FOLDER", t.TempDir())
	t.Setenv("LOGGER_LEVEL", "not-a-level")

	app, err := NewApplication(context.Background())

	require.Error(t, err)
	require.Nil(t, app)
	require.ErrorContains(t, err, "initialize logger")
}

func TestNewApplication_PoolFailure(t *testing.T) {
	setLoggerEnv(t)
	setUnreachablePostgresEnv(t)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	app, err := NewApplication(ctx)

	require.Error(t, err)
	require.Nil(t, app)
	require.ErrorContains(t, err, "initialize PostgreSQL pool")
}
