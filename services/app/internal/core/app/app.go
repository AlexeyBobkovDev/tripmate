package core_app

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	route_generator_api_v1 "github.com/AlexeyBobkovDev/tripmate/contracts/gen/go/tripmate/route_generator/api/v1"
	core_config "github.com/AlexeyBobkovDev/tripmate/services/app/config"
	_ "github.com/AlexeyBobkovDev/tripmate/services/app/docs"
	core_crypto_argon2id "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/crypto/argon2id"
	core_logger "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/logger"
	core_postgres_pool "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/repository/postgres/pool"
	core_pgx_pool "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/repository/postgres/pool/pgx"
	grpc_interceptors "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/transport/grpc"
	core_middleware "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/transport/http/middleware"
	core_server "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/transport/http/server"
	routes_postgres_repository "github.com/AlexeyBobkovDev/tripmate/services/app/internal/features/routes/repository/postgres"
	routes_service "github.com/AlexeyBobkovDev/tripmate/services/app/internal/features/routes/service"
	routes_transport_http "github.com/AlexeyBobkovDev/tripmate/services/app/internal/features/routes/transport/http"
	trips_postgres_repository "github.com/AlexeyBobkovDev/tripmate/services/app/internal/features/trips/repository/postgres"
	trips_service "github.com/AlexeyBobkovDev/tripmate/services/app/internal/features/trips/service"
	trips_transport_http "github.com/AlexeyBobkovDev/tripmate/services/app/internal/features/trips/transport/http"
	users_postgres_repository "github.com/AlexeyBobkovDev/tripmate/services/app/internal/features/users/repository/postgres"
	users_service "github.com/AlexeyBobkovDev/tripmate/services/app/internal/features/users/service"
	users_transport_http "github.com/AlexeyBobkovDev/tripmate/services/app/internal/features/users/transport/http"
)

// Application owns the HTTP server and its dependencies: the logger,
// PostgreSQL pool, and password hasher. Create it with NewApplication and
// release it with Close.
type Application struct {
	Logger         *core_logger.Logger
	Pool           core_postgres_pool.Pool
	PasswordHasher users_service.PasswordManager

	server *core_server.HTTPServer
}

// Run serves HTTP traffic until ctx is canceled, then shuts down gracefully
// within five seconds. It returns an error if the server fails or cannot be
// shut down.
func (app *Application) Run(ctx context.Context) error {
	app.Logger.Debug("initializing new time zone")

	return app.server.Run(ctx)
}

// Handler returns the HTTP handler serving all registered routes with their
// middlewares applied.
func (app *Application) Handler() http.Handler {
	return app.server.Handler()
}

// Close releases the PostgreSQL pool and flushes the logger. It returns an
// error only if the logger cannot be closed.
func (app *Application) Close() error {
	if app.Pool != nil {
		app.Pool.Close()
	}

	if app.Logger != nil {
		return app.Logger.Close()
	}
	return nil
}

// NewApplication builds the application from environment configuration: it
// creates the logger, PostgreSQL pool, route generator gRPC client, password
// hasher, and HTTP server with all feature routes registered. When isProd is
// true, CORS and rate limiting middlewares are enabled. The ctx is used while
// establishing the PostgreSQL pool. The caller must Close the result to release
// its resources.
func NewApplication(ctx context.Context, isProd bool) (*Application, error) {
	logger, err := core_logger.NewLogger(core_logger.NewConfigMust())
	if err != nil {
		return nil, fmt.Errorf("initialize logger: %w", err)
	}

	logger.Debug("initializing new postgres pool")
	poolCfg := core_pgx_pool.NewConfigMust()
	pool, err := core_pgx_pool.NewPool(ctx, poolCfg)
	if err != nil {
		if closeLoggerErr := logger.Close(); closeLoggerErr != nil {
			return nil, errors.Join(
				fmt.Errorf("close logger: %w", closeLoggerErr),
				fmt.Errorf("initialize PostgreSQL pool: %w", err),
			)
		}
		return nil, fmt.Errorf("initialize PostgreSQL pool: %w", err)
	}

	logger.Debug("initialize grpc client")

	routeGeneratorConfig := core_config.NewRouteGeneratorConfigMust()
	conn, err := grpc.NewClient(
		routeGeneratorConfig.RouteGeneratorServerToConnect,
		grpc.WithUnaryInterceptor(grpc_interceptors.Validation()),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, fmt.Errorf("initialize gRPC client: %w", err)
	}

	grpcClient := route_generator_api_v1.NewRouteGeneratorServiceClient(conn)

	logger.Debug("successfully initialized grpc client")

	passwordHasherCfg := core_config.NewPasswordHasherConfigMust()
	passwordHasher := core_crypto_argon2id.NewArgon2IDHash(
		passwordHasherCfg.Memory,
		passwordHasherCfg.Iterations,
		passwordHasherCfg.Parallelism,
		passwordHasherCfg.SaltLength,
		passwordHasherCfg.KeyLength,
	)

	usersPostgresRepository := users_postgres_repository.NewUsersRepository(pool)
	usersService := users_service.NewUsersService(
		usersPostgresRepository,
		passwordHasher,
	)
	usersTransport := users_transport_http.NewUsersHTTPHandler(usersService)

	apiVersionRouterV1 := core_server.NewAPIRouter(
		core_server.APIVersionV1,
	)
	apiVersionRouterV1.RegisterRoutes(usersTransport.Routes()...)

	tripsPostgresRepository := trips_postgres_repository.NewTripsRepository(pool)
	tripsService := trips_service.NewTripsService(tripsPostgresRepository)
	tripsTransport := trips_transport_http.NewTripsHTTPHandler(tripsService)
	apiVersionRouterV1.RegisterRoutes(tripsTransport.Routes()...)

	routesPostgresRepository := routes_postgres_repository.NewRoutesRepository(pool)
	routesService := routes_service.NewRoutesService(routesPostgresRepository, tripsService, grpcClient)
	routesTransport := routes_transport_http.NewRoutesHTTPHandler(routesService)
	apiVersionRouterV1.RegisterRoutes(routesTransport.Routes()...)

	logger.Debug("initializing new server")

	var httpServer *core_server.HTTPServer
	middlewareConfig := core_middleware.NewConfigMust()
	corsConfiguration := core_middleware.NewCORSConfigMust()
	if isProd {
		httpServer = core_server.NewHTTPServer(
			core_server.NewConfigMust(),
			logger,
			core_middleware.CORSMiddleware(
				corsConfiguration,
			),
			core_middleware.RateLimiterMiddleware(
				middlewareConfig.MaxReqAmount,
				middlewareConfig.WindowSize,
			),
			core_middleware.LoggerMiddleware(logger),
			core_middleware.RequestIDMiddleware(),
			core_middleware.TraceMiddleware(),
			core_middleware.RecoveryMiddleware(),
		)
	} else {
		httpServer = core_server.NewHTTPServer(
			core_server.NewConfigMust(),
			logger,
			core_middleware.LoggerMiddleware(logger),
			core_middleware.RequestIDMiddleware(),
			core_middleware.TraceMiddleware(),
			core_middleware.RecoveryMiddleware(),
		)
	}
	httpServer.RegisterHealth()
	httpServer.RegisterSwagger()
	logger.Debug("successfully initialized server")
	httpServer.RegisterRouters(apiVersionRouterV1)

	return &Application{
		Logger:         logger,
		Pool:           pool,
		PasswordHasher: passwordHasher,
		server:         httpServer,
	}, nil
}
