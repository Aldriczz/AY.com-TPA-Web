package main

import (
	"context"
	"os"

	"gitHub.com/Aldriczz/AY.com-backend/common/utils"
	"gitHub.com/Aldriczz/AY.com-backend/services/email-service/internal/handlers"
	"github.com/joho/godotenv"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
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

	logger.Info("Starting Email Service",
		zap.String("environment", environment))

	rabbitmqURI := os.Getenv("RABBITMQ_URI")
	if rabbitmqURI == "" {
		rabbitmqURI = "amqp://guest:guest@rabbitmq:5672/"
	}

	logger.Info("Connecting to RabbitMQ", zap.String("uri", rabbitmqURI))
	rabbit, err := utils.NewRabbitMQ(rabbitmqURI)
	if err != nil {
		logger.Error("Failed to connect to RabbitMQ", zap.Error(err))
		os.Exit(1)
	}
	defer rabbit.Close()

	consumer := handlers.NewEmailConsumer(rabbit, logger)

	go func() {
		logger.Info("Starting email consumer")
		err := consumer.StartConsumer(context.Background())
		if err != nil {
			logger.Error("Failed to start email consumer", zap.Error(err))
			os.Exit(1)
		}
	}()

	select {}
}