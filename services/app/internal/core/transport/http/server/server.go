package core_server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"

	httpSwagger "github.com/swaggo/http-swagger/v2"
	"go.uber.org/zap"

	"github.com/AlexeyBobkovDev/tripmate/services/app/docs"
	core_logger "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/logger"
	core_middleware "github.com/AlexeyBobkovDev/tripmate/services/app/internal/core/transport/http/middleware"
)

// HTTPServer serves the API, health check, and Swagger UI on a configured
// address.
type HTTPServer struct {
	mux         *http.ServeMux
	config      Config
	logger      *core_logger.Logger
	Middlewares []core_middleware.Middleware
}

// Handler returns the server's mux wrapped in its middlewares.
func (s *HTTPServer) Handler() http.Handler {
	return core_middleware.ChainMiddleware(
		s.mux,
		s.Middlewares...,
	)
}

// Run starts the HTTP server and blocks until ctx is canceled or the server
// fails. On cancellation it shuts down gracefully within five seconds, falling
// back to a forced close, and returns any server or shutdown error.
func (s *HTTPServer) Run(ctx context.Context) error {
	server := &http.Server{
		Addr:              s.config.Addr,
		Handler:           s.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      75 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    16 << 10, // 16 KiB
	}

	errCh := make(chan error, 1)
	var wg sync.WaitGroup

	wg.Go(func() {
		s.logger.Debug("start HTTP server", zap.String("addr", s.config.Addr))
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			s.logger.Debug("failed to start HTTP server", zap.Error(err))
			errCh <- err
		}
	})

	select {
	case <-ctx.Done():
		shutDownCtx, shutDownCancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer shutDownCancel()

		if errShutdown := server.Shutdown(shutDownCtx); errShutdown != nil {
			errClose := server.Close()

			wg.Wait()

			if errClose != nil {
				combinedError := errors.Join(errShutdown, errClose)
				s.logger.Error("force shutdown failed", zap.Error(combinedError))
				return fmt.Errorf("force shutdown http server: %w", combinedError)
			}

			s.logger.Error("graceful shutdown failed", zap.Error(errShutdown))
			return fmt.Errorf("graceful shutdown http server: %w", errShutdown)
		}
		wg.Wait()
		s.logger.Debug("server stopped correctly")
	case err := <-errCh:
		wg.Wait()
		s.logger.Error("http server stopped unexpectedly", zap.Error(err))
		return fmt.Errorf("http server stopped unexpectedly: %w", err)
	}

	return nil
}

// RegisterRouters mounts each router under /api/<version>/. The router's
// middlewares are already applied to its routes by RegisterRoutes, so they are
// not applied again here. It panics when a router is nil.
func (s *HTTPServer) RegisterRouters(routers ...*APIRouter) {
	for _, router := range routers {
		if router == nil || router.mux == nil {
			panic("cannot register nil router or mux")
		}

		path := "/api/" + router.APIVersion.ToString()

		s.mux.Handle(
			path+"/",
			http.StripPrefix(path, router.mux),
		)
	}
}

// RegisterHealth adds a /health endpoint that always responds 200.
func (s *HTTPServer) RegisterHealth() {
	s.mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
}

// RegisterSwagger serves the Swagger UI at /swagger/ and the generated OpenAPI
// document at /swagger/doc.json.
func (s *HTTPServer) RegisterSwagger() {
	s.mux.Handle(
		"/swagger/",
		httpSwagger.Handler(
			httpSwagger.URL("/swagger/doc.json"),
			httpSwagger.DefaultModelsExpandDepth(-1),
		),
	)

	s.mux.HandleFunc(
		"/swagger/doc.json",
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			if _, err := w.Write([]byte(docs.SwaggerInfo.ReadDoc())); err != nil {
				// The headers are already sent, so the error cannot be
				// reported to the client anymore.
				return
			}
		},
	)
}

// NewHTTPServer returns a server listening on config.Addr that logs with logger
// and applies middlewares to every route.
func NewHTTPServer(
	config Config,
	logger *core_logger.Logger,
	middlewares ...core_middleware.Middleware,
) *HTTPServer {
	return &HTTPServer{
		mux:         http.NewServeMux(),
		config:      config,
		logger:      logger,
		Middlewares: middlewares,
	}
}
