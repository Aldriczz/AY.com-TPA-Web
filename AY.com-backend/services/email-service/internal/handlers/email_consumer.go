package handlers

import (
	"context"
	"encoding/json"
	"os"
	"os/signal"
	"syscall"

	"gitHub.com/Aldriczz/AY.com-backend/common/utils"
	"github.com/streadway/amqp"
	"go.uber.org/zap"
)

type EmailConsumer struct {
	rabbitMQ     *utils.RabbitMQ
	logger       utils.Logger
	emailHandler *EmailHandler
}

func NewEmailConsumer(rabbitMQ *utils.RabbitMQ, logger utils.Logger) *EmailConsumer {
	environment := os.Getenv("ENVIRONMENT")
	if environment == "production" {
		logger = utils.New(false, zap.InfoLevel)
	}
	
	return &EmailConsumer{
		rabbitMQ:     rabbitMQ,
		logger:       logger,
		emailHandler: NewEmailHandler(logger),
	}
}

const (
	EmailQueueName = "email_queue"
)

func (c *EmailConsumer) SupportedEmailTypes() []string {
	return []string{
		string(utils.EmailFollowed),
		string(utils.EmailLiked),
		string(utils.EmailReplied),
		string(utils.EmailMentioned),
		string(utils.EmailWelcome),
		string(utils.EmailResetPassword),
		string(utils.EmailVerification),
		string(utils.EmailPremiumApproved),
		string(utils.EmailPremiumRejected),
	}
}

func (c *EmailConsumer) StartConsumer(ctx context.Context) error {
	c.logger.Info("Starting email consumer...")
	
	err := c.setupExchangeAndQueue()
	if err != nil {
		c.logger.Error("Failed to set up exchange and queue", zap.Error(err))
		return err
	}

	msgs, err := c.rabbitMQ.ConsumeMessages(EmailQueueName, "email-service")
	if err != nil {
		c.logger.Error("Failed to start consuming messages", zap.Error(err))
		return err
	}

	c.logger.Info("Email consumer started", 
		zap.String("queue", EmailQueueName),
		zap.String("consumer", "email-service"))

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	go c.processMessages(msgs)

	<-stop
	c.logger.Info("Shutting down email consumer...")

	return nil
}

func (c *EmailConsumer) setupExchangeAndQueue() error {
	c.logger.Debug("Declaring exchange", 
		zap.String("exchange", utils.EmailExchangeName), 
		zap.String("type", utils.EmailExchangeType))
		
	err := c.rabbitMQ.DeclareExchange(utils.EmailExchangeName, utils.EmailExchangeType, true)
	if err != nil {
		return err
	}

	c.logger.Debug("Declaring queue", zap.String("queue", EmailQueueName))
	queue, err := c.rabbitMQ.DeclareQueue(EmailQueueName, true)
	if err != nil {
		return err
	}

	emailTypes := c.SupportedEmailTypes()

	for _, eventType := range emailTypes {
		err = c.rabbitMQ.BindQueue(queue.Name, utils.EmailExchangeName, eventType)
		if err != nil {
			return err
		}
		c.logger.Debug("Bound queue to exchange", 
			zap.String("queue", queue.Name),
			zap.String("exchange", utils.EmailExchangeName),
			zap.String("routingKey", eventType))
	}
	
	return nil
}

func (c *EmailConsumer) processMessages(msgs <-chan amqp.Delivery) {
	for msg := range msgs {
		c.logger.Debug("Received email message", 
			zap.String("body", string(msg.Body)),
			zap.String("routingKey", msg.RoutingKey))

		var event utils.EmailEvent
		err := json.Unmarshal(msg.Body, &event)
		if err != nil {
			c.logger.Error("Error unmarshaling message", 
				zap.Error(err),
				zap.String("body", string(msg.Body)))
			msg.Nack(false, false)
			continue
		}

		err = c.handleEmailEvent(event)
		if err != nil {
			c.logger.Error("Failed to process email event", 
				zap.Error(err),
				zap.String("eventType", string(event.EventType)))
			msg.Nack(false, true)
			continue
		}

		msg.Ack(false)
		c.logger.Info("Processed email event", 
			zap.String("recipientID", event.RecipientID),
			zap.String("recipientEmail", event.RecipientEmail),
			zap.String("eventType", string(event.EventType)))
	}
}

func (c *EmailConsumer) handleEmailEvent(event utils.EmailEvent) error {
	switch event.EventType {
		case utils.SendEmail, utils.EmailVerification:
			return c.emailHandler.SendEmail(EmailData{
				To:      event.RecipientEmail,
				Subject: event.Subject,
				Body:    event.Content,
				IsHTML:  true,
			})
		
	default:
		c.logger.Warn("Unknown email event type", 
			zap.String("eventType", string(event.EventType)))
		return nil
	}
}