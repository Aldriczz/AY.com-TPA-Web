package handlers

import (
	"bytes"
	"crypto/tls"
	"fmt"
	"net/smtp"
	"os"

	"gitHub.com/Aldriczz/AY.com-backend/common/utils"
	"go.uber.org/zap"
)

type EmailHandler struct {
	logger   utils.Logger
	host     string
	port     string
	username string
	password string
	from     string
}

func NewEmailHandler(logger utils.Logger) *EmailHandler {
	host := os.Getenv("SMTP_HOST")
	if host == "" {
		host = "smtp.gmail.com"
	}
	
	port := os.Getenv("SMTP_PORT")
	if port == "" {
		port = "587"
	}
	
	username := os.Getenv("EMAIL_SENDER")
	password := os.Getenv("APP_PASSWORD")
	from := os.Getenv("EMAIL_SENDER")
	if from == "" {
		from = username
	}
	
	return &EmailHandler{
		logger:   logger,
		host:     host,
		port:     port,
		username: username,
		password: password,
		from:     from,
	}
}

type EmailData struct {
	To      string
	Subject string
	Body    string
	IsHTML  bool
}

func (h *EmailHandler) SendEmail(data EmailData) error {
	h.logger.Info("Sending email",
		zap.String("to", data.To),
		zap.String("subject", data.Subject))
	
	// Setup message headers
	var message bytes.Buffer
	message.WriteString(fmt.Sprintf("From: %s\r\n", h.from))
	message.WriteString(fmt.Sprintf("To: %s\r\n", data.To))
	message.WriteString(fmt.Sprintf("Subject: %s\r\n", data.Subject))
	message.WriteString("MIME-Version: 1.0\r\n")
	message.WriteString("Content-Type: text/html; charset=utf-8\r\n\r\n")
	message.WriteString(data.Body)
	
	smtpServer := fmt.Sprintf("%s:%s", h.host, h.port)
	
	tlsConfig := &tls.Config{
		InsecureSkipVerify: true,
		ServerName: h.host,
	}
	
	client, err := smtp.Dial(smtpServer)
	if err != nil {
		h.logger.Error("Failed to connect", zap.Error(err))
		return err
	}
	defer client.Quit()
	
	// Start TLS with skip verification
	if err = client.StartTLS(tlsConfig); err != nil {
		h.logger.Error("TLS failed", zap.Error(err))
		return err
	}
	
	// Authenticate
	auth := smtp.PlainAuth("", h.username, h.password, h.host)
	if err = client.Auth(auth); err != nil {
		h.logger.Error("Auth failed", zap.Error(err))
		return err
	}
	
	// Set from/to
	if err = client.Mail(h.from); err != nil {
		return err
	}
	if err = client.Rcpt(data.To); err != nil {
		return err
	}
	
	// Write the message
	w, err := client.Data()
	if err != nil {
		return err
	}
	_, err = w.Write(message.Bytes())
	if err != nil {
		return err
	}
	err = w.Close()
	if err != nil {
		return err
	}
	
	h.logger.Info("Email sent successfully",
		zap.String("to", data.To),
		zap.String("subject", data.Subject))
	
	return nil
}