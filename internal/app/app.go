package app

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/s1lentmol/grpc-chat/internal/config"
	"github.com/s1lentmol/grpc-chat/internal/database"
	"github.com/s1lentmol/grpc-chat/internal/repository"
	"github.com/s1lentmol/grpc-chat/internal/server/grpc"
	"github.com/s1lentmol/grpc-chat/internal/server/rest"
	"github.com/s1lentmol/grpc-chat/internal/service"
	"github.com/s1lentmol/grpc-chat/pkg/logger"
	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"
)

const (
	defaultConfigFilePath = "./configs/default_config.env"
)

// App represents the application
type App struct {
	cfg          *config.Config
	db           *database.PostgresDatabase
	grpcServer   *grpc.Server
	restServer   *rest.Server
	log          *logger.Logger
	shutdownChan chan os.Signal
}

// New creates a new App instance
func New(ctx context.Context) (*App, error) {
	// Parse command line flags
	configFilePath := flag.String("config", defaultConfigFilePath, "grpc-chat configuration file path")
	flag.Parse()

	// Load configuration
	cfg, err := config.Load(*configFilePath)
	if err != nil {
		return nil, fmt.Errorf("failed to load configuration: %w", err)
	}

	// Initialize logger
	log, err := logger.New(logger.Config{
		Level:       cfg.Logger.Level,
		Environment: cfg.App.Environment,
		OutputPaths: []string{"stdout"},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to initialize logger: %w", err)
	}

	// Set global logger
	if err := logger.Init(logger.Config{
		Level:       cfg.Logger.Level,
		Environment: cfg.App.Environment,
		OutputPaths: []string{"stdout"},
	}); err != nil {
		return nil, fmt.Errorf("failed to set global logger: %w", err)
	}

	log.Info("Starting grpc-chat application",
		zap.String("environment", cfg.App.Environment),
		zap.String("log_level", cfg.Logger.Level),
	)

	// Initialize database
	db, err := database.NewPostgresDatabase(ctx, cfg.Database)
	if err != nil {
		log.Error("Failed to connect to database", zap.Error(err))
		return nil, fmt.Errorf("failed to create database: %w", err)
	}

	log.Info("Successfully connected to database",
		zap.Int32("max_conns", cfg.Database.MaxConns),
		zap.Int32("min_conns", cfg.Database.MinConns),
	)

	// Initialize repositories
	userRepository := repository.NewPostgresUserRepository(db)

	// Initialize services
	userTokenService := service.NewUserTokenService(cfg.Auth.Secret, cfg.Auth.TokenDuration)
	userService := service.NewUserService(userTokenService, userRepository)
	chatTokenService := service.NewChatTokenService(cfg.Auth.Secret)
	shortCodeService := service.NewShortCodeService(cfg.App.ShortCodeLength)
	roomService := service.NewRoomService(cfg.App.MaxMessageQueueSize)

	// Initialize gRPC server
	grpcServer := grpc.NewServer(
		chatTokenService,
		userTokenService,
		shortCodeService,
		roomService,
		grpc.WithAddress(cfg.GRPC.Address),
		grpc.WithPort(cfg.GRPC.Port),
	)

	// Initialize REST server
	restServer := rest.NewServer(
		userService,
		rest.WithAddress(cfg.GetRESTAddress()),
		rest.WithReadTimeout(cfg.REST.ReadTimeout),
		rest.WithWriteTimeout(cfg.REST.WriteTimeout),
		rest.WithIdleTimeout(cfg.REST.IdleTimeout),
	)

	// Setup signal handling
	shutdownChan := make(chan os.Signal, 1)
	signal.Notify(shutdownChan, os.Interrupt, syscall.SIGTERM, syscall.SIGINT)

	return &App{
		cfg:          cfg,
		db:           db,
		grpcServer:   grpcServer,
		restServer:   restServer,
		log:          log,
		shutdownChan: shutdownChan,
	}, nil
}

// Run runs the grpc-chat application
func Run() error {
	ctx := context.Background()

	app, err := New(ctx)
	if err != nil {
		return fmt.Errorf("failed to create app: %w", err)
	}

	return app.Start(ctx)
}

// Start starts the application servers
func (a *App) Start(ctx context.Context) error {
	// Create error group for managing goroutines
	g, gCtx := errgroup.WithContext(ctx)

	// Start REST server
	g.Go(func() error {
		a.log.Info("Starting REST server",
			zap.String("address", a.cfg.GetRESTAddress()),
		)

		if err := a.restServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			a.log.Error("REST server failed", zap.Error(err))
			return fmt.Errorf("REST server error: %w", err)
		}
		return nil
	})

	// Start gRPC server
	g.Go(func() error {
		a.log.Info("Starting gRPC server",
			zap.String("address", a.cfg.GetGRPCAddress()),
		)

		if err := a.grpcServer.ListenAndServe(); err != nil {
			a.log.Error("gRPC server failed", zap.Error(err))
			return fmt.Errorf("gRPC server error: %w", err)
		}
		return nil
	})

	// Handle graceful shutdown
	g.Go(func() error {
		select {
		case <-gCtx.Done():
			a.log.Info("Context cancelled, initiating shutdown")
			return gCtx.Err()
		case sig := <-a.shutdownChan:
			a.log.Info("Received shutdown signal", zap.String("signal", sig.String()))
			return a.Shutdown()
		}
	})

	// Wait for all goroutines
	if err := g.Wait(); err != nil && !errors.Is(err, context.Canceled) {
		a.log.Error("Application error", zap.Error(err))
		return err
	}

	a.log.Info("Application stopped successfully")
	return nil
}

// Shutdown gracefully shuts down the application
func (a *App) Shutdown() error {
	a.log.Info("Shutting down application...",
		zap.Duration("timeout", a.cfg.App.ShutdownTimeout),
	)

	ctx, cancel := context.WithTimeout(context.Background(), a.cfg.App.ShutdownTimeout)
	defer cancel()

	// Create error group for parallel shutdown
	g, _ := errgroup.WithContext(ctx)

	// Shutdown REST server
	g.Go(func() error {
		a.log.Info("Shutting down REST server")
		if err := a.restServer.Shutdown(ctx); err != nil {
			a.log.Error("Failed to shutdown REST server", zap.Error(err))
			return fmt.Errorf("REST server shutdown error: %w", err)
		}
		a.log.Info("REST server shut down successfully")
		return nil
	})

	// Shutdown gRPC server
	g.Go(func() error {
		a.log.Info("Shutting down gRPC server")
		a.grpcServer.GracefulStop()
		a.log.Info("gRPC server shut down successfully")
		return nil
	})

	// Wait for servers to shutdown
	if err := g.Wait(); err != nil {
		a.log.Error("Error during server shutdown", zap.Error(err))
	}

	// Close database connections
	a.log.Info("Closing database connections")
	a.db.Close()

	// Sync logger
	if err := a.log.Sync(); err != nil {
		// Ignore sync errors on stdout/stderr
		if !errors.Is(err, syscall.ENOTTY) {
			a.log.Error("Failed to sync logger", zap.Error(err))
		}
	}

	a.log.Info("Application shutdown complete")
	return nil
}
