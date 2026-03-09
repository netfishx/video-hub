// Package server wires all modules and runs the HTTP server.
package server

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/casbin/casbin/v2"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ethanwang/video-hub/internal/auth"
	"github.com/ethanwang/video-hub/internal/config"
	"github.com/ethanwang/video-hub/internal/creator"
	"github.com/ethanwang/video-hub/internal/dashboard"
	"github.com/ethanwang/video-hub/internal/db"
	"github.com/ethanwang/video-hub/internal/loginlog"
	"github.com/ethanwang/video-hub/internal/menu"
	"github.com/ethanwang/video-hub/internal/oplog"
	"github.com/ethanwang/video-hub/internal/review"
	"github.com/ethanwang/video-hub/internal/role"
	"github.com/ethanwang/video-hub/internal/user"
	"github.com/ethanwang/video-hub/internal/video"
)

// Server holds all dependencies and runs the HTTP server.
type Server struct {
	cfg      *config.Config
	pool     *pgxpool.Pool
	enforcer *casbin.Enforcer
	oplogSvc *oplog.Service
	httpSrv  *http.Server
}

// New creates a fully-wired Server from configuration.
func New(cfg *config.Config) (*Server, error) {
	pool, err := pgxpool.New(context.Background(), cfg.Database.DSN())
	if err != nil {
		return nil, fmt.Errorf("connect database: %w", err)
	}

	queries := db.New(pool)

	enforcer, err := casbin.NewEnforcer(cfg.Casbin.ModelPath)
	if err != nil {
		pool.Close()
		return nil, fmt.Errorf("create casbin enforcer: %w", err)
	}

	jwtSvc := auth.NewJWTService(cfg.JWT.Secret, cfg.JWT.Expire)

	s3Client, err := video.NewS3Client(cfg.S3)
	if err != nil {
		pool.Close()
		return nil, fmt.Errorf("create s3 client: %w", err)
	}

	// Services
	loginlogSvc := loginlog.NewService(queries)
	oplogSvc := oplog.NewService(queries)
	authSvc := auth.NewService(queries, jwtSvc)
	userSvc := user.NewService(queries)
	roleSvc := role.NewService(queries, pool, enforcer)
	menuSvc := menu.NewService(queries)
	videoSvc := video.NewService(queries, s3Client)
	reviewSvc := review.NewService(queries, pool)
	creatorSvc := creator.NewService(queries)
	dashboardSvc := dashboard.NewService(queries)

	// Handlers
	authHandler := auth.NewHandler(authSvc, loginlogSvc)
	userHandler := user.NewHandler(userSvc)
	roleHandler := role.NewHandler(roleSvc)
	menuHandler := menu.NewHandler(menuSvc)
	videoHandler := video.NewHandler(videoSvc)
	reviewHandler := review.NewHandler(reviewSvc)
	creatorHandler := creator.NewHandler(creatorSvc)
	dashboardHandler := dashboard.NewHandler(dashboardSvc)
	oplogHandler := oplog.NewHandler(queries)
	loginlogHandler := loginlog.NewHandler(queries)

	srv := &Server{
		cfg:      cfg,
		pool:     pool,
		enforcer: enforcer,
		oplogSvc: oplogSvc,
	}

	router := srv.setupRoutes(
		jwtSvc, authHandler, userHandler, roleHandler, menuHandler,
		videoHandler, reviewHandler, creatorHandler, dashboardHandler,
		oplogHandler, loginlogHandler,
	)

	srv.httpSrv = &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Server.Port),
		Handler: router,
	}

	return srv, nil
}

// Start begins the oplog worker and starts listening for HTTP requests.
func (s *Server) Start(ctx context.Context) error {
	s.oplogSvc.Start(ctx)
	slog.Info("server starting", "addr", s.httpSrv.Addr)
	return s.httpSrv.ListenAndServe()
}

// Handler returns the HTTP handler (router) for use in tests.
func (s *Server) Handler() http.Handler {
	return s.httpSrv.Handler
}

// Enforcer returns the Casbin enforcer for policy management.
func (s *Server) Enforcer() *casbin.Enforcer {
	return s.enforcer
}

// Pool returns the database connection pool (for test setup/teardown).
func (s *Server) Pool() *pgxpool.Pool {
	return s.pool
}

// Close releases database connections without HTTP shutdown (for test cleanup).
func (s *Server) Close() {
	s.pool.Close()
}

// Shutdown gracefully stops the HTTP server, oplog worker, and database pool.
func (s *Server) Shutdown(ctx context.Context) error {
	if s.httpSrv != nil {
		if err := s.httpSrv.Shutdown(ctx); err != nil {
			slog.Error("http shutdown error", "error", err)
		}
	}
	<-s.oplogSvc.Done()
	s.pool.Close()
	return nil
}
