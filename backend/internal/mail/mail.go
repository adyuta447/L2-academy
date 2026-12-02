// Package mail sends the transactional emails (password reset, email verification).
package mail

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/mail"
	"net/smtp"
	"strings"
	"time"

	"github.com/l2-academy/backend/internal/config"
)

const smtpTimeout = 15 * time.Second

// Sender delivers one plain-text email.
type Sender interface {
	Send(ctx context.Context, to, subject, body string) error
}

// New returns the SMTP sender when SMTP_HOST is set, otherwise a sender that writes emails to the log.
// config.Load requires SMTP_HOST in production, so the log sender only ever runs in development.
func New(cfg config.Config) Sender {
	if cfg.SMTPHost == "" {
		return logSender{}
	}

	return smtpSender{host: cfg.SMTPHost, port: cfg.SMTPPort, username: cfg.SMTPUsername, password: cfg.SMTPPassword, from: cfg.MailFrom}
}

// logSender prints the email, including links with secrets: development only.
type logSender struct{}

func (logSender) Send(_ context.Context, to, subject, body string) error {
	slog.Info("email (SMTP_HOST not set, not delivered)", "to", to, "subject", subject, "body", body)

	return nil
}

type smtpSender struct{ host, port, username, password, from string }

func (s smtpSender) Send(ctx context.Context, to, subject, body string) error {
	if strings.ContainsAny(to+subject, "\r\n") {
		return errors.New("refusing header with line break")
	}

	from, err := mail.ParseAddress(s.from)
	if err != nil {
		return fmt.Errorf("parse MAIL_FROM: %w", err)
	}
	rcpt, err := mail.ParseAddress(to)
	if err != nil {
		return fmt.Errorf("parse recipient: %w", err)
	}

	dialer := net.Dialer{Timeout: smtpTimeout}
	conn, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort(s.host, s.port))
	if err != nil {
		return fmt.Errorf("connect to smtp: %w", err)
	}
	// One deadline for the whole conversation: a stalled server must not hang a request forever.
	if err := conn.SetDeadline(time.Now().Add(smtpTimeout)); err != nil {
		_ = conn.Close()
		return fmt.Errorf("set smtp deadline: %w", err)
	}

	c, err := smtp.NewClient(conn, s.host)
	if err != nil {
		_ = conn.Close()
		return fmt.Errorf("start smtp session: %w", err)
	}
	defer c.Close()

	if err := s.negotiate(c); err != nil {
		return err
	}

	msg := "From: " + from.String() + "\r\nTo: " + rcpt.String() + "\r\nSubject: " + subject +
		"\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n" + body

	if err := send(c, from.Address, rcpt.Address, msg); err != nil {
		return err
	}

	return c.Quit()
}

// negotiate upgrades to TLS when offered and authenticates when credentials are configured.
// smtp.PlainAuth itself refuses to send the password over an unencrypted connection.
func (s smtpSender) negotiate(c *smtp.Client) error {
	if ok, _ := c.Extension("STARTTLS"); ok {
		if err := c.StartTLS(tlsConfig(s.host)); err != nil {
			return fmt.Errorf("smtp starttls: %w", err)
		}
	}

	if s.username != "" {
		if err := c.Auth(smtp.PlainAuth("", s.username, s.password, s.host)); err != nil {
			return fmt.Errorf("smtp auth: %w", err)
		}
	}

	return nil
}

func send(c *smtp.Client, from, to, msg string) error {
	if err := c.Mail(from); err != nil {
		return fmt.Errorf("smtp MAIL FROM: %w", err)
	}
	if err := c.Rcpt(to); err != nil {
		return fmt.Errorf("smtp RCPT TO: %w", err)
	}

	w, err := c.Data()
	if err != nil {
		return fmt.Errorf("smtp DATA: %w", err)
	}
	if _, err := w.Write([]byte(msg)); err != nil {
		_ = w.Close()
		return fmt.Errorf("smtp write body: %w", err)
	}

	return w.Close()
}
