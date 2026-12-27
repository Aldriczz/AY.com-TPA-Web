package main

import (
	"net"
	"os"
	"os/signal"
	"syscall"

	pb "gitHub.com/Aldriczz/AY.com-backend/common/proto/user"
	"gitHub.com/Aldriczz/AY.com-backend/common/utils"
	"gitHub.com/Aldriczz/AY.com-backend/services/user-service/internal/database"
	"gitHub.com/Aldriczz/AY.com-backend/services/user-service/internal/handlers"
	"gitHub.com/Aldriczz/AY.com-backend/services/user-service/internal/repository"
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

	logger.Info("Starting User Service",
		zap.String("environment", environment))

	db := database.InitDB()
	// Migrate drops existing tables, so it only runs on an empty database.
	if !db.Migrator().HasTable("users") {
		database.Migrate(db)
		database.Seed(db)
	}
	
	logger.Info("Establishing connection to Supabase Service")
	supabaseConn, err := grpc.Dial(utils.EnvOr("SUPABASE_SERVICE_ADDR", "supabase-service:50054"), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		logger.Error("Failed to connect to Supabase Service", zap.Error(err))
		os.Exit(1)
	}
	defer supabaseConn.Close()
	
	logger.Debug("Initializing Redis service")
	redisSvc := utils.NewRedisService(utils.EnvOr("REDIS_ADDR", "redis-service:6379"), "", 0)

	logger.Debug("Setting up repositories")
	userRepo := repository.NewUserRepository(db, logger)
	
	logger.Debug("Setting up handlers")
	userHandler := handlers.NewUserHandler(userRepo, supabaseConn, logger)

	grpcServer := grpc.NewServer()
	grpcHandler := handlers.NewGrpcUserHandler(userHandler, redisSvc, logger) 
	pb.RegisterUserServiceServer(grpcServer, grpcHandler)
	
	logger.Debug("Starting gRPC server")
	grpcListener, err := net.Listen("tcp", ":50051")
	if err != nil {
		logger.Error("Failed to listen for gRPC", zap.Error(err))
		os.Exit(1)
	}
	
	go func() {
		logger.Info("gRPC server started", zap.String("port", ":50051"))
		if err := grpcServer.Serve(grpcListener); err != nil {
			logger.Error("Failed to serve gRPC", zap.Error(err))
			os.Exit(1)
		}
	}()
	
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	
	logger.Info("Shutting down User Service...")
	grpcServer.GracefulStop()
	logger.Info("Shutdown complete")
}