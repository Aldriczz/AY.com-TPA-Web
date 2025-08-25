package main

import (
	"net"
	"os"
	"os/signal"
	"syscall"

	pb "gitHub.com/Aldriczz/AY.com-backend/common/proto/supabase"
	"gitHub.com/Aldriczz/AY.com-backend/common/utils"
	"gitHub.com/Aldriczz/AY.com-backend/services/supabase-service/internal/handlers"
	"github.com/joho/godotenv"
	"github.com/supabase-community/supabase-go"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"google.golang.org/grpc"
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

	logger.Info("Starting Supabase Service", 
		zap.String("environment", environment))

	supabaseURL := os.Getenv("SUPABASE_URL")
	supabaseKey := os.Getenv("SUPABASE_KEY")
	
	logger.Info("Connecting to Supabase", 
		zap.String("url", supabaseURL))
	
	client, err := supabase.NewClient(supabaseURL, supabaseKey, &supabase.ClientOptions{})
	if err != nil {
		logger.Error("Failed to create Supabase client", zap.Error(err))
		os.Exit(1)
	}
	
	logger.Debug("Setting up gRPC server")
	grpcServer := grpc.NewServer()
	grpcHandler := handlers.NewGrpcSupabaseHandler(handlers.NewSupabaseHandler(client))
	pb.RegisterSupabaseServiceServer(grpcServer, grpcHandler)
	
	logger.Debug("Starting gRPC server")
	grpcListener, err := net.Listen("tcp", ":50054")
	if err != nil {
		logger.Error("Failed to listen for gRPC", zap.Error(err))
		os.Exit(1)
	}
	
	go func() {
		logger.Info("gRPC server started", zap.String("port", ":50054"))
		if err := grpcServer.Serve(grpcListener); err != nil {
			logger.Error("Failed to serve gRPC", zap.Error(err))
			os.Exit(1)
		}
	}()
	
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	
	logger.Info("Shutting down Supabase Service...")
	grpcServer.GracefulStop()
	logger.Info("Shutdown complete")
}