package main

import (
	"context"
	"net"
	"os"
	"os/signal"
	"syscall"

	pb "gitHub.com/Aldriczz/AY.com-backend/common/proto/notification"
	"gitHub.com/Aldriczz/AY.com-backend/common/utils"
	"gitHub.com/Aldriczz/AY.com-backend/services/notification-service/internal/database"
	"gitHub.com/Aldriczz/AY.com-backend/services/notification-service/internal/handlers"
	"gitHub.com/Aldriczz/AY.com-backend/services/notification-service/internal/repository"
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

	logger.Info("Starting Notification Service",
		zap.String("environment", environment))

	logger.Debug("Initializing database")
	db := database.InitDB()
	// Migrate drops existing tables, so it only runs on an empty database.
	if !db.Migrator().HasTable("notifications") {
		database.Migrate(db)
	}
	
	rabbitmqURI := os.Getenv("RABBITMQ_URI")
	if rabbitmqURI == "" {
		rabbitmqURI = "amqp://guest:guest@rabbitmq:5672/"
	}

	logger.Info("Connecting to RabbitMQ")
	rabbit, err := utils.NewRabbitMQ(rabbitmqURI)
	if err != nil {
		logger.Error("Failed to connect to RabbitMQ", zap.Error(err))
		os.Exit(1)
	}
	defer rabbit.Close()

	logger.Debug("Setting up repositories and handlers")
	notificationRepo := repository.NewNotificationRepository(db)
	consumer := handlers.NewNotificationConsumer(notificationRepo, rabbit)

	go func() {
		logger.Info("Starting RabbitMQ consumer")
		err := consumer.StartConsumer(context.Background())
		if err != nil {
			logger.Error("Failed to start RabbitMQ consumer", zap.Error(err))
			os.Exit(1)
		}
	}()

	logger.Info("Establishing connection to User Service")
	userConn, err := grpc.Dial(utils.EnvOr("USER_SERVICE_ADDR", "user-service:50051"), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		logger.Error("Failed to connect to user service", zap.Error(err))
		os.Exit(1)
	}
	defer userConn.Close()

	notificationHandler := handlers.NewNotificationHandler(notificationRepo)

	grpcServer := grpc.NewServer()
	grpcHandler := handlers.NewGrpcNotificationHandler(notificationHandler, userConn) 
	pb.RegisterNotificationServiceServer(grpcServer, grpcHandler)

	logger.Debug("Starting gRPC server")
	grpcListener, err := net.Listen("tcp", ":50055")
	if err != nil {
		logger.Error("Failed to listen for gRPC", zap.Error(err))
		os.Exit(1)
	}
	
	go func() {
		logger.Info("gRPC server started", zap.String("port", ":50055"))
		if err := grpcServer.Serve(grpcListener); err != nil {
			logger.Error("Failed to serve gRPC", zap.Error(err))
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	
	logger.Info("Shutting down Notification Service...")
	grpcServer.GracefulStop()
	logger.Info("Shutdown complete")
}