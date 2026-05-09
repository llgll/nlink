package utils

import (
	"fmt"
	"net"
	"net/smtp"
	"strings"
)

// EmailConfig holds SMTP email configuration.
type EmailConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
	From     string `mapstructure:"from"`
	UseTLS   bool   `mapstructure:"use_tls"`
}

// EmailMessage represents an email message.
type EmailMessage struct {
	From    string
	To      []string
	CC      []string
	BCC     []string
	Subject string
	Body    string
	IsHTML  bool
}

// EmailClient handles sending emails via SMTP.
type EmailClient struct {
	config *EmailConfig
	addr   string
	auth   smtp.Auth
}

// NewEmailClient creates a new EmailClient with the given configuration.
func NewEmailClient(cfg *EmailConfig) *EmailClient {
	client := &EmailClient{
		config: cfg,
		addr:   net.JoinHostPort(cfg.Host, fmt.Sprintf("%d", cfg.Port)),
	}

	if cfg.Username != "" && cfg.Password != "" {
		client.auth = smtp.PlainAuth("", cfg.Username, cfg.Password, cfg.Host)
	}

	return client
}

// Send sends an email message.
func (c *EmailClient) Send(msg *EmailMessage) error {
	if len(msg.To) == 0 {
		return fmt.Errorf("at least one recipient is required")
	}

	// Build the message
	headers := make(map[string]string)
	headers["From"] = msg.From
	if headers["From"] == "" {
		headers["From"] = c.config.From
	}
	headers["To"] = strings.Join(msg.To, ", ")
	if len(msg.CC) > 0 {
		headers["Cc"] = strings.Join(msg.CC, ", ")
	}
	headers["Subject"] = msg.Subject
	if msg.IsHTML {
		headers["MIME-Version"] = "1.0"
		headers["Content-Type"] = "text/html; charset=UTF-8"
	} else {
		headers["Content-Type"] = "text/plain; charset=UTF-8"
	}

	var builder strings.Builder
	for k, v := range headers {
		builder.WriteString(fmt.Sprintf("%s: %s\r\n", k, v))
	}
	builder.WriteString("\r\n")
	builder.WriteString(msg.Body)

	body := builder.String()

	// Collect all recipients
	recipients := make([]string, 0, len(msg.To)+len(msg.CC)+len(msg.BCC))
	recipients = append(recipients, msg.To...)
	recipients = append(recipients, msg.CC...)
	recipients = append(recipients, msg.BCC...)

	// Send the email
	if c.auth != nil {
		return smtp.SendMail(c.addr, c.auth, headers["From"], recipients, []byte(body))
	}

	return sendMailWithoutAuth(c.addr, headers["From"], recipients, []byte(body))
}

// SendSimple sends a simple text email to a single recipient.
func (c *EmailClient) SendSimple(to, subject, body string) error {
	return c.Send(&EmailMessage{
		To:      []string{to},
		Subject: subject,
		Body:    body,
		IsHTML:  false,
	})
}

// SendHTML sends an HTML email to a single recipient.
func (c *EmailClient) SendHTML(to, subject, htmlBody string) error {
	return c.Send(&EmailMessage{
		To:      []string{to},
		Subject: subject,
		Body:    htmlBody,
		IsHTML:  true,
	})
}

// sendMailWithoutAuth sends email without authentication.
func sendMailWithoutAuth(addr, from string, to []string, msg []byte) error {
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		return fmt.Errorf("failed to connect to SMTP server: %w", err)
	}
	defer conn.Close()

	client, err := smtp.NewClient(conn, addr)
	if err != nil {
		return fmt.Errorf("failed to create SMTP client: %w", err)
	}
	defer client.Close()

	if err := client.Mail(from); err != nil {
		return fmt.Errorf("failed to set sender: %w", err)
	}

	for _, recipient := range to {
		if err := client.Rcpt(recipient); err != nil {
			return fmt.Errorf("failed to set recipient %s: %w", recipient, err)
		}
	}

	writer, err := client.Data()
	if err != nil {
		return fmt.Errorf("failed to open data writer: %w", err)
	}

	if _, err := writer.Write(msg); err != nil {
		return fmt.Errorf("failed to write message: %w", err)
	}

	if err := writer.Close(); err != nil {
		return fmt.Errorf("failed to close data writer: %w", err)
	}

	return client.Quit()
}
