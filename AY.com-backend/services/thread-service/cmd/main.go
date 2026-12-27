package main

import (
	"net"
	"os"
	"os/signal"
	"syscall"

	pb "gitHub.com/Aldriczz/AY.com-backend/common/proto/thread"
	"gitHub.com/Aldriczz/AY.com-backend/common/utils"
	"gitHub.com/Aldriczz/AY.com-backend/services/thread-service/internal/database"
	"gitHub.com/Aldriczz/AY.com-backend/services/thread-service/internal/handlers"
	"gitHub.com/Aldriczz/AY.com-backend/services/thread-service/internal/repository"
	"github.com/joho/godotenv"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	godotenv.Load()

	environment := os.Getenv("ENVIRONMENT")
	isDevMode := environment == "development" || environment == ""

	logLevel := zapcore.InfoLevel
	if isDevMode {
		logLevel = zapcore.DebugLevel
	}

	logger := utils.New(isDevMode, logLevel)
	defer logger.Sync()

	logger.Info("Starting Thread Service",
		zap.String("environment", environment))

	db := database.InitDB()
	// Migrate drops existing tables, so it only runs on an empty database.
	if !db.Migrator().HasTable("threads") {
		if err := database.Migrate(db); err != nil {
			logger.Error("Failed to migrate database", zap.Error(err))
			os.Exit(1)
		}
		if err := database.Seed(db); err != nil {
			logger.Error("Failed to seed database", zap.Error(err))
			os.Exit(1)
		}
	}

	logger.Info("Establishing connection to Supabase Service")
	supabaseConn, err := grpc.Dial(utils.EnvOr("SUPABASE_SERVICE_ADDR", "supabase-service:50054"), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		logger.Error("Failed to connect to Supabase service", zap.Error(err))
		os.Exit(1)
	}
	defer supabaseConn.Close()

	logger.Info("Establishing connection to User Service")
	userConn, err := grpc.Dial(utils.EnvOr("USER_SERVICE_ADDR", "user-service:50051"), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		logger.Error("Failed to connect to User service", zap.Error(err))
		os.Exit(1)
	}
	defer userConn.Close()

	logger.Debug("Initializing Redis service")
	redisSvc := utils.NewRedisService(utils.EnvOr("REDIS_ADDR", "redis-service:6379"), "", 0)

	logger.Debug("Setting up repositories")
	threadRepo := repository.NewThreadRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)
	
	logger.Debug("Setting up handlers")
	threadHandler := handlers.NewThreadHandler(threadRepo, supabaseConn)
	categoryHandler := handlers.NewCategoryHandler(categoryRepo)

	grpcServer := grpc.NewServer()
	grpcHandler := handlers.NewGrpcThreadHandler(threadHandler, userConn, redisSvc)
	
	grpcHandler.SetCategoryHandler(categoryHandler)
	
	pb.RegisterThreadServiceServer(grpcServer, grpcHandler)
	
	logger.Debug("Starting gRPC server")
	grpcListener, err := net.Listen("tcp", ":50053")
	if err != nil {
		logger.Error("Failed to listen for gRPC", zap.Error(err))
		os.Exit(1)
	}
	
	go func() {
		logger.Info("gRPC server started", zap.String("port", ":50053"))
		if err := grpcServer.Serve(grpcListener); err != nil {
			logger.Error("Failed to serve gRPC", zap.Error(err))
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	
	logger.Info("Shutting down Thread Service...")
	grpcServer.GracefulStop()
	logger.Info("Shutdown complete")
}