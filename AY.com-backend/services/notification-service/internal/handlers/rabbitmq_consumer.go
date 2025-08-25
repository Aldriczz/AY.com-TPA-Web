package handlers

import (
	"context"
	"encoding/json"
	"os"
	"os/signal"
	"syscall"

	"gitHub.com/Aldriczz/AY.com-backend/common/utils"
	"gitHub.com/Aldriczz/AY.com-backend/services/notification-service/internal/repository"
	"github.com/streadway/amqp"
	"go.uber.org/zap"
)

type NotificationConsumer struct {
	notificationRepo *repository.NotificationRepository
	rabbitMQ         *utils.RabbitMQ
	logger           utils.Logger
}

func NewNotificationConsumer(notificationRepo *repository.NotificationRepository, rabbitMQ *utils.RabbitMQ) *NotificationConsumer {
	logger := utils.New(true, zap.DebugLevel)
	
	environment := os.Getenv("ENVIRONMENT")
	if environment == "production" {
		logger = utils.New(false, zap.InfoLevel)
	}
	
	return &NotificationConsumer{
		notificationRepo: notificationRepo,
		rabbitMQ:         rabbitMQ,
		logger:           logger,
	}
}

const (
	QueueName = "notification_queue"
)

func (c *NotificationConsumer) SupportedNotificationTypes() []string {
	return []string{
		string(utils.NotificationLikeThread),
		string(utils.NotificationRetweetThread),
		string(utils.NotificationReplyThread),
		string(utils.NotificationMentionUser),
		string(utils.NotificationFollowUser),
	}
}

func (c *NotificationConsumer) StartConsumer(ctx context.Context) error {
	c.logger.Info("Starting notification consumer...")
	
	err := c.setupExchangeAndQueue()
	if err != nil {
		c.logger.Error("Failed to set up exchange and queue", zap.Error(err))
		return err
	}

	msgs, err := c.rabbitMQ.ConsumeMessages(QueueName, "notification-service")
	if err != nil {
		c.logger.Error("Failed to start consuming messages", zap.Error(err))
		return err
	}

	c.logger.Info("Notification consumer started", 
		zap.String("queue", QueueName),
		zap.String("consumer", "notification-service"))

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	go c.processMessages(msgs)

	<-stop
	c.logger.Info("Shutting down notification consumer...")

	return nil
}

func (c *NotificationConsumer) setupExchangeAndQueue() error {
	c.logger.Debug("Declaring exchange", 
		zap.String("exchange", utils.DefaultExchangeName), 
		zap.String("type", utils.DefaultExchangeType))
		
	err := c.rabbitMQ.DeclareExchange(utils.DefaultExchangeName, utils.DefaultExchangeType, true)
	if err != nil {
		return err
	}

	c.logger.Debug("Declaring queue", zap.String("queue", QueueName))
	queue, err := c.rabbitMQ.DeclareQueue(QueueName, true)
	if err != nil {
		return err
	}

	notificationTypes := c.SupportedNotificationTypes()

	for _, eventType := range notificationTypes {
		err = c.rabbitMQ.BindQueue(queue.Name, utils.DefaultExchangeName, eventType)
		if err != nil {
			return err
		}
		c.logger.Debug("Bound queue to exchange", 
			zap.String("queue", queue.Name),
			zap.String("exchange", utils.DefaultExchangeName),
			zap.String("routingKey", eventType))
	}
	
	return nil
}

func (c *NotificationConsumer) processMessages(msgs <-chan amqp.Delivery) {
	for msg := range msgs {
		c.logger.Debug("Received notification message", 
			zap.String("body", string(msg.Body)),
			zap.String("routingKey", msg.RoutingKey))

		var event utils.NotificationEvent
		err := json.Unmarshal(msg.Body, &event)
		if err != nil {
			c.logger.Error("Error unmarshaling message", 
				zap.Error(err),
				zap.String("body", string(msg.Body)))
			msg.Nack(false, false)
			continue
		}

		notification := repository.ConvertEventToNotification(event)
		response := c.notificationRepo.SaveNotification(context.Background(), notification)

		if !response.Success {
			c.logger.Error("Failed to save notification", 
				zap.String("message", response.Message),
				zap.String("recipientID", event.RecipientID),
				zap.String("eventType", string(event.EventType)))
			msg.Nack(false, true)
			continue
		}

		msg.Ack(false)
		c.logger.Info("Processed notification", 
			zap.String("recipientID", event.RecipientID),
			zap.String("eventType", string(event.EventType)),
			zap.String("actorID", event.ActorID))
	}
}