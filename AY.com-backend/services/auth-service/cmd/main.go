package main

import (
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	pb "gitHub.com/Aldriczz/AY.com-backend/common/proto/auth"
	"gitHub.com/Aldriczz/AY.com-backend/common/utils"
	"gitHub.com/Aldriczz/AY.com-backend/services/auth-service/internal/handlers"
	"gitHub.com/Aldriczz/AY.com-backend/services/auth-service/internal/repository"
	"github.com/joho/godotenv"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	godotenv.Load()

	environment := os.Getenv("ENVIRONMENT")
	jwtKey := os.Getenv("ACCESS_SECRET_JWT")
	jwtRefreshKey := os.Getenv("REFRESH_SECRET_KEY")
	isDevMode := environment == "development" || environment == ""

	logLevel := zapcore.InfoLevel
	if isDevMode {
		logLevel = zapcore.DebugLevel
	}

	logger := utils.New(isDevMode, logLevel)
	defer logger.Sync()

	logger.Info("Starting Auth Service",
		zap.String("environment", environment))

	logger.Info("Establishing connection to User Service")
	userConn, err := grpc.Dial(utils.EnvOr("USER_SERVICE_ADDR", "user-service:50051"), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		logger.Error("Failed to connect to user service", zap.Error(err))
		os.Exit(1)
	}
	defer userConn.Close()

	logger.Debug("Setting up repositories")
	authRepo := repository.NewAuthRepository(userConn)
	
	logger.Debug("Initializing JWT utilities")
	jwtUtil := utils.NewJWTUtil(
		jwtKey, 
		jwtRefreshKey,
		"AY.com", 
		time.Minute * 60,       
		time.Hour*24,  	)
	
	logger.Debug("Setting up Redis service")
	redisSvc := utils.NewRedisService(utils.EnvOr("REDIS_ADDR", "redis-service:6379"), "", 0)
	
	logger.Debug("Setting up handlers")
	authHandler := handlers.NewAutHandler(authRepo, jwtUtil, redisSvc)
	
	grpcServer := grpc.NewServer()
	grpcHandler := handlers.NewAuthGrpcHandler(authHandler)
	pb.RegisterAuthServiceServer(grpcServer, grpcHandler)
	
	logger.Debug("Starting gRPC server")
	grpcListener, err := net.Listen("tcp", ":50052")
	if err != nil {
		logger.Error("Failed to listen for gRPC", zap.Error(err))
		os.Exit(1)
	}
	
	go func() {
		logger.Info("gRPC server started", zap.String("port", ":50052"))
		if err := grpcServer.Serve(grpcListener); err != nil {
			logger.Error("Failed to serve gRPC", zap.Error(err))
			os.Exit(1)
		}
	}()
	
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	
	logger.Info("Shutting down Auth Service...")
	grpcServer.GracefulStop()
	logger.Info("Shutdown complete")
}