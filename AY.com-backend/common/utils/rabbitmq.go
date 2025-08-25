package utils

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/streadway/amqp"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

const (
	DefaultExchangeName = "notifications"
	DefaultExchangeType = "topic"
	EmailExchangeName   = "emails"
	EmailExchangeType   = "topic"

	MaxRetryAttempts = 10
	RetryInterval    = 2 * time.Second
)

const (
	NotificationLikeThread    NotificationEventType = "like_thread"
	NotificationRetweetThread NotificationEventType = "retweet_thread"
	NotificationReplyThread   NotificationEventType = "reply_thread"
	NotificationMentionUser   NotificationEventType = "mention_user"
	NotificationFollowUser    NotificationEventType = "follow_user"
)

const (
	SendEmail         EmailEventType = "send_email"
	WelcomeEmail      EmailEventType = "welcome_email"
	NewsletterEmail   EmailEventType = "newsletter_email"
	NotificationEmail EmailEventType = "notification_email"
)

type NotificationEvent struct {
	EventType    NotificationEventType `json:"event_type"`
	ActorID      string                `json:"actor_id"`
	RecipientID  string                `json:"recipient_id"`
	ResourceID   string                `json:"resource_id"`
	ResourceType string                `json:"resource_type"`
	Message      string                `json:"message"`
	Timestamp    time.Time             `json:"timestamp"`
	Data         any                   `json:"data,omitempty"`
}

type EmailEvent struct {
	EventType      EmailEventType `json:"event_type"`
	ActorID        string         `json:"actor_id"`
	RecipientID    string         `json:"recipient_id"`
	RecipientEmail string         `json:"recipient_email"`
	RecipientName  string         `json:"recipient_name"`
	Subject        string         `json:"subject"`
	Content        string         `json:"content"`
	Timestamp      time.Time      `json:"timestamp"`
	Data           any            `json:"data,omitempty"`
}

type RabbitMQ struct {
	conn    *amqp.Connection
	channel *amqp.Channel
	uri     string
	logger  Logger
}

func NewRabbitMQ(uri string) (*RabbitMQ, error) {
	environment := os.Getenv("ENVIRONMENT")
	isDevMode := environment == "development" || environment == ""
	logLevel := zapcore.InfoLevel
	if isDevMode {
		logLevel = zapcore.DebugLevel
	}
	logger := New(isDevMode, logLevel)

	var conn *amqp.Connection
	var err error

	for attempt := 1; attempt <= MaxRetryAttempts; attempt++ {
		logger.Info("Connecting to RabbitMQ",
			zap.String("uri", uri),
			zap.Int("attempt", attempt),
			zap.Int("maxAttempts", MaxRetryAttempts))

		conn, err = amqp.Dial(uri)
		if err == nil {
			break
		}

		if attempt < MaxRetryAttempts {
			logger.Warn("Failed to connect to RabbitMQ, retrying",
				zap.Error(err),
				zap.Duration("retryInterval", RetryInterval))
			time.Sleep(RetryInterval)
		} else {
			logger.Error("Failed to connect to RabbitMQ after multiple attempts",
				zap.Int("attempts", MaxRetryAttempts),
				zap.Error(err))
			return nil, fmt.Errorf("failed to connect to RabbitMQ after %d attempts: %v", MaxRetryAttempts, err)
		}
	}

	channel, err := conn.Channel()
	if err != nil {
		conn.Close()
		logger.Error("Failed to open a channel", zap.Error(err))
		return nil, fmt.Errorf("failed to open a channel: %v", err)
	}

	logger.Info("Successfully connected to RabbitMQ")

	return &RabbitMQ{
		conn:    conn,
		channel: channel,
		uri:     uri,
		logger:  logger,
	}, nil
}

func (r *RabbitMQ) DeclareExchange(name string, kind string, durable bool) error {
	r.logger.Debug("Declaring exchange",
		zap.String("name", name),
		zap.String("kind", kind),
		zap.Bool("durable", durable))

	err := r.channel.ExchangeDeclare(
		name,
		kind,
		durable,
		false,
		false,
		false,
		nil,
	)

	if err != nil {
		r.logger.Error("Failed to declare exchange",
			zap.String("name", name),
			zap.Error(err))
	} else {
		r.logger.Debug("Exchange declared successfully", zap.String("name", name))
	}

	return err
}

func (r *RabbitMQ) DeclareQueue(name string, durable bool) (amqp.Queue, error) {
	r.logger.Debug("Declaring queue",
		zap.String("name", name),
		zap.Bool("durable", durable))

	queue, err := r.channel.QueueDeclare(
		name,
		durable,
		false,
		false,
		false,
		nil,
	)

	if err != nil {
		r.logger.Error("Failed to declare queue",
			zap.String("name", name),
			zap.Error(err))
	} else {
		r.logger.Debug("Queue declared successfully",
			zap.String("name", name),
			zap.Int("messages", queue.Messages))
	}

	return queue, err
}

func (r *RabbitMQ) BindQueue(queueName, exchangeName, routingKey string) error {
	r.logger.Debug("Binding queue to exchange",
		zap.String("queue", queueName),
		zap.String("exchange", exchangeName),
		zap.String("routingKey", routingKey))

	err := r.channel.QueueBind(
		queueName,
		routingKey,
		exchangeName,
		false,
		nil,
	)

	if err != nil {
		r.logger.Error("Failed to bind queue",
			zap.String("queue", queueName),
			zap.String("exchange", exchangeName),
			zap.String("routingKey", routingKey),
			zap.Error(err))
	} else {
		r.logger.Debug("Queue bound successfully",
			zap.String("queue", queueName),
			zap.String("exchange", exchangeName),
			zap.String("routingKey", routingKey))
	}

	return err
}

func (r *RabbitMQ) PublishMessage(exchangeName, routingKey string, message []byte) error {
	r.logger.Debug("Publishing message",
		zap.String("exchange", exchangeName),
		zap.String("routingKey", routingKey),
		zap.Int("messageSize", len(message)))

	err := r.channel.Publish(
		exchangeName,
		routingKey,
		false,
		false,
		amqp.Publishing{
			ContentType:  "application/json",
			DeliveryMode: amqp.Persistent,
			Timestamp:    time.Now(),
			Body:         message,
		},
	)

	if err != nil {
		r.logger.Error("Failed to publish message",
			zap.String("exchange", exchangeName),
			zap.String("routingKey", routingKey),
			zap.Error(err))
	} else {
		r.logger.Debug("Message published successfully",
			zap.String("exchange", exchangeName),
			zap.String("routingKey", routingKey))
	}

	return err
}

func (r *RabbitMQ) ConsumeMessages(queueName string, consumer string) (<-chan amqp.Delivery, error) {
	r.logger.Debug("Starting to consume messages",
		zap.String("queue", queueName),
		zap.String("consumer", consumer))

	msgs, err := r.channel.Consume(
		queueName,
		consumer,
		false,
		false,
		false,
		false,
		nil,
	)

	if err != nil {
		r.logger.Error("Failed to consume messages",
			zap.String("queue", queueName),
			zap.String("consumer", consumer),
			zap.Error(err))
	} else {
		r.logger.Info("Started consuming messages",
			zap.String("queue", queueName),
			zap.String("consumer", consumer))
	}

	return msgs, err
}

func (r *RabbitMQ) PublishNotificationEvent(exchangeName string, event NotificationEvent) error {
	eventJSON, err := json.Marshal(event)
	if err != nil {
		r.logger.Error("Error marshalling notification event", zap.Error(err))
		return fmt.Errorf("error marshalling notification event: %v", err)
	}

	routingKey := string(event.EventType)
	r.logger.Debug("Publishing notification event",
		zap.String("eventType", string(event.EventType)),
		zap.String("recipientID", event.RecipientID),
		zap.String("actorID", event.ActorID))

	err = r.PublishMessage(exchangeName, routingKey, eventJSON)
	if err != nil {
		return fmt.Errorf("error publishing notification event: %v", err)
	}

	r.logger.Info("Published notification event",
		zap.String("eventType", string(event.EventType)),
		zap.String("recipientID", event.RecipientID),
		zap.String("exchange", exchangeName))
	return nil
}

func (r *RabbitMQ) PublishEmailEvent(exchangeName string, event EmailEvent) error {
	eventJSON, err := json.Marshal(event)
	if err != nil {
		r.logger.Error("Error marshalling email event", zap.Error(err))
		return fmt.Errorf("error marshalling email event: %v", err)
	}

	routingKey := string(event.EventType)
	r.logger.Debug("Publishing email event",
		zap.String("eventType", string(event.EventType)),
		zap.String("recipientID", event.RecipientID),
		zap.String("actorID", event.ActorID))

	err = r.PublishMessage(exchangeName, routingKey, eventJSON)
	if err != nil {
		return fmt.Errorf("error publishing email event: %v", err)
	}

	r.logger.Info("Published notification event",
		zap.String("eventType", string(event.EventType)),
		zap.String("recipientID", event.RecipientID),
		zap.String("exchange", exchangeName))
	return nil
}

func (r *RabbitMQ) Close() {
	r.logger.Debug("Closing RabbitMQ connections")

	if r.channel != nil {
		if err := r.channel.Close(); err != nil {
			r.logger.Error("Error closing channel", zap.Error(err))
		}
	}

	if r.conn != nil {
		if err := r.conn.Close(); err != nil {
			r.logger.Error("Error closing connection", zap.Error(err))
		}
	}

	r.logger.Info("RabbitMQ connections closed")
}