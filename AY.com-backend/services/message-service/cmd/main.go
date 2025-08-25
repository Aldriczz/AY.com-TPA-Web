package main

import (
	"net"
	"os"
	"os/signal"
	"syscall"

	pb "gitHub.com/Aldriczz/AY.com-backend/common/proto/message"
	"gitHub.com/Aldriczz/AY.com-backend/common/utils"
	"gitHub.com/Aldriczz/AY.com-backend/services/message-service/internal/database"
	"gitHub.com/Aldriczz/AY.com-backend/services/message-service/internal/handlers"
	"gitHub.com/Aldriczz/AY.com-backend/services/message-service/internal/repository"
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

	logger.Info("Starting Message Service",
		zap.String("environment", environment))

	logger.Debug("Initializing database")
	db := database.InitDB()
	// database.Migrate(db)
	// database.Seed(db)

	logger.Info("Establishing connection to User Service")
	userConn, err := grpc.Dial("user-service:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		logger.Error("Failed to connect to User service", zap.Error(err))
		os.Exit(1)
	}
	defer userConn.Close()

	logger.Info("Establishing connection to Supabase Service")
	supabaseConn, err := grpc.Dial("supabase-service:50054", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		logger.Error("Failed to connect to Supabase service", zap.Error(err))
		os.Exit(1)
	}
	defer supabaseConn.Close()

	logger.Debug("Initializing Redis service")
	redisSvc := handlers.NewRedisService("redis-service:6379", "", 0)

	logger.Debug("Setting up repositories and handlers")
	grpcServer := grpc.NewServer()

	messageRepo := repository.NewMessageRepository(db)
	messageHandler := handlers.NewMessageHandler(messageRepo, userConn, supabaseConn)
	grpcHandler := handlers.NewMessageGrpcHandler(messageHandler, redisSvc)

	pb.RegisterMessageServiceServer(grpcServer, grpcHandler)

	logger.Debug("Starting gRPC server")
	grpcListener, err := net.Listen("tcp", ":50056")
	if err != nil {
		logger.Error("Failed to listen for gRPC", zap.Error(err))
		os.Exit(1)
	}
	
	go func() {
		logger.Info("gRPC server started", zap.String("port", ":50056"))
		if err := grpcServer.Serve(grpcListener); err != nil {
			logger.Error("Failed to serve gRPC", zap.Error(err))
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	
	logger.Info("Shutting down Message Service...")
	grpcServer.GracefulStop()
	logger.Info("Shutdown complete")
}