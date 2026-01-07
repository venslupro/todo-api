package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	todov1 "github.com/venslupro/todo-api/api/gen/todo/v1"
	"github.com/venslupro/todo-api/internal/app/handlers"
	"github.com/venslupro/todo-api/internal/app/routes"
	"github.com/venslupro/todo-api/internal/app/service"
	"github.com/venslupro/todo-api/internal/config"
	"github.com/venslupro/todo-api/internal/infrastructure/database"
	"github.com/venslupro/todo-api/internal/infrastructure/redis"
	"github.com/venslupro/todo-api/internal/pkg/auth"
	"github.com/venslupro/todo-api/internal/pkg/storage"
)

// main is the entry point of the application.
func main() {
	if handleMigrationCommands() {
		return
	}

	cfg := loadConfiguration()
	dbRepo, redisClient := initializeInfrastructure(cfg)
	defer dbRepo.Close()
	defer redisClient.Close()

	services := initializeServices(dbRepo, redisClient, cfg)
	handlers := initializeHandlers(services, cfg)

	startServers(cfg, handlers, services)
}

// handleMigrationCommands checks for migration commands and executes them.
// Returns true if a migration command was executed.
func handleMigrationCommands() bool {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "migrate":
			migrateCommand()
			return true
		case "check-migrations":
			checkMigrationCommand()
			return true
		}
	}
	return false
}

// loadConfiguration loads and validates application configuration.
func loadConfiguration() *config.Config {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}
	return cfg
}

// initializeInfrastructure initializes database and Redis connections.
func initializeInfrastructure(cfg *config.Config) (*database.PostgresRepository, *redis.Client) {
	dbRepo, err := database.NewPostgresRepository(&cfg.Database)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	redisClient, err := redis.NewClient(redis.Config{
		Host:     cfg.Redis.Host,
		Port:     cfg.Redis.Port,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})
	if err != nil {
		log.Fatalf("Failed to initialize Redis: %v", err)
	}

	return dbRepo, redisClient
}

// ServiceContainer holds all initialized services.
type ServiceContainer struct {
	AuthService      *service.AuthService
	TeamService      *service.TeamService
	TODOService      *service.TODOService
	MediaService     *service.MediaService
	WebSocketService *service.WebSocketService
	JWTManager       *auth.JWTManager
}

// initializeServices creates and returns all application services.
func initializeServices(dbRepo *database.PostgresRepository, redisClient *redis.Client, cfg *config.Config) *ServiceContainer {
	// Initialize repositories
	userRepo := database.NewPostgresUserRepository(dbRepo.DB())
	teamRepo := database.NewPostgresTeamRepository(dbRepo.DB())
	mediaRepo := database.NewPostgresMediaRepository(dbRepo.DB())
	todoRepo := dbRepo
	_ = redis.NewCacheRepository(redisClient) // cacheRepo - will be used when caching is implemented

	// Initialize JWT manager
	jwtMgr := auth.NewJWTManager(cfg.Auth.JWTSecret, cfg.Auth.AccessTokenExpiry)

	// Initialize WebSocket service
	websocketService := service.NewWebSocketService()

	// Initialize S3 storage service for media uploads
	var s3Storage *storage.S3Storage
	if cfg.Storage.Type == "s3" && cfg.Storage.S3Bucket != "" {
		s3Config := &storage.S3Config{
			Region:          cfg.Storage.S3Region,
			AccessKeyID:     cfg.Storage.S3Key,
			SecretAccessKey: cfg.Storage.S3Secret,
			BucketName:      cfg.Storage.S3Bucket,
		}
		s3Storage, _ = storage.NewS3Storage(s3Config) // Ignore error for now, will handle in media service
	}

	// Initialize services
	authService := service.NewAuthService(userRepo, jwtMgr)
	teamService := service.NewTeamService(teamRepo, websocketService)
	todoService := service.NewTODOService(todoRepo, websocketService)
	mediaService := service.NewMediaService(mediaRepo, s3Storage)

	return &ServiceContainer{
		AuthService:      authService,
		TeamService:      teamService,
		TODOService:      todoService,
		MediaService:     mediaService,
		WebSocketService: websocketService,
		JWTManager:       jwtMgr,
	}
}

// HandlerContainer holds all initialized handlers.
type HandlerContainer struct {
	TODOHandler      *handlers.TODOHandler
	AuthHandler      *handlers.AuthHandler
	TeamHandler      *handlers.TeamHandler
	MediaHandler     *handlers.MediaHandler
	WebSocketHandler *handlers.WebSocketHandler
}

// initializeHandlers creates and returns all application handlers.
func initializeHandlers(services *ServiceContainer, cfg *config.Config) *HandlerContainer {
	todoHandler := handlers.NewTODOHandler(services.TODOService)
	authHandler := handlers.NewAuthHandler(services.AuthService, services.JWTManager)
	teamHandler := handlers.NewTeamHandler(services.TeamService)
	mediaHandler := handlers.NewMediaHandler(services.MediaService)
	websocketHandler := handlers.NewWebSocketHandler(services.WebSocketService, services.AuthService, services.TeamService)

	return &HandlerContainer{
		TODOHandler:      todoHandler,
		AuthHandler:      authHandler,
		TeamHandler:      teamHandler,
		MediaHandler:     mediaHandler,
		WebSocketHandler: websocketHandler,
	}
}

// startServers starts the gRPC and HTTP servers.
func startServers(cfg *config.Config, handlers *HandlerContainer, services *ServiceContainer) {
	// Start WebSocket service
	go services.WebSocketService.Run()

	// Start gRPC server
	_, grpcServer := startGRPCServer(cfg, handlers)
	defer grpcServer.GracefulStop()

	// Start HTTP server
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	httpServer := startHTTPServer(ctx, cfg, handlers)
	defer gracefulShutdown(ctx, httpServer, grpcServer)

	// Wait for interrupt signal
	waitForShutdownSignal()
}

// startGRPCServer starts the gRPC server and returns the listener and server.
func startGRPCServer(cfg *config.Config, handlers *HandlerContainer) (net.Listener, *grpc.Server) {
	grpcListener, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.Server.GRPCPort))
	if err != nil {
		log.Fatalf("Failed to listen on gRPC port: %v", err)
	}

	grpcServer := grpc.NewServer()
	todov1.RegisterTODOServiceServer(grpcServer, handlers.TODOHandler)
	todov1.RegisterAuthServiceServer(grpcServer, handlers.AuthHandler)
	todov1.RegisterTeamServiceServer(grpcServer, handlers.TeamHandler)
	todov1.RegisterMediaServiceServer(grpcServer, handlers.MediaHandler)

	go func() {
		log.Printf("Starting gRPC server on port %d", cfg.Server.GRPCPort)
		if err := grpcServer.Serve(grpcListener); err != nil {
			log.Fatalf("Failed to serve gRPC: %v", err)
		}
	}()

	return grpcListener, grpcServer
}

// startHTTPServer starts the HTTP server and returns the server instance.
func startHTTPServer(ctx context.Context, cfg *config.Config, handlers *HandlerContainer) *http.Server {
	httpMux := http.NewServeMux()
	gatewayMux := setupGateway(ctx, cfg)

	// Mount gRPC-Gateway under /api/ to avoid exposing all /v1/ paths
	httpMux.Handle("/api/", gatewayMux)

	// Register WebSocket routes
	routes.RegisterWebSocketRoutes(httpMux, handlers.WebSocketHandler)

	// Register search routes
	routes.RegisterSearchRoutes(httpMux, handlers.TODOHandler)

	httpServer := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.Server.HTTPPort),
		Handler:           httpMux,
		ReadHeaderTimeout: 30 * time.Second,
	}

	go func() {
		log.Printf("Starting HTTP server on port %d", cfg.Server.HTTPPort)
		log.Printf("API available at http://localhost:%d/v1/", cfg.Server.HTTPPort)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to serve HTTP: %v", err)
		}
	}()

	return httpServer
}

// setupGateway configures and returns the gRPC-Gateway multiplexer.
func setupGateway(ctx context.Context, cfg *config.Config) *runtime.ServeMux {
	gatewayMux := runtime.NewServeMux()
	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}

	endpoint := fmt.Sprintf("localhost:%d", cfg.Server.GRPCPort)

	if err := todov1.RegisterTODOServiceHandlerFromEndpoint(ctx, gatewayMux, endpoint, opts); err != nil {
		log.Fatalf("Failed to register TODO service gateway: %v", err)
	}

	if err := todov1.RegisterAuthServiceHandlerFromEndpoint(ctx, gatewayMux, endpoint, opts); err != nil {
		log.Fatalf("Failed to register Auth service gateway: %v", err)
	}

	if err := todov1.RegisterTeamServiceHandlerFromEndpoint(ctx, gatewayMux, endpoint, opts); err != nil {
		log.Fatalf("Failed to register Team service gateway: %v", err)
	}

	if err := todov1.RegisterMediaServiceHandlerFromEndpoint(ctx, gatewayMux, endpoint, opts); err != nil {
		log.Fatalf("Failed to register Media service gateway: %v", err)
	}

	return gatewayMux
}

// waitForShutdownSignal waits for interrupt signal to shutdown the servers.
func waitForShutdownSignal() {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down servers...")
}

// gracefulShutdown performs graceful shutdown of HTTP and gRPC servers.
func gracefulShutdown(ctx context.Context, httpServer *http.Server, grpcServer *grpc.Server) {
	cancelCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(cancelCtx); err != nil {
		log.Printf("Error shutting down HTTP server: %v", err)
	}

	grpcServer.GracefulStop()
	log.Println("Servers stopped")
}
