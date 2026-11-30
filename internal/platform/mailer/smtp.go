package mailer

import (
	"context"
	"fmt"
	"time"

	"github.com/sohan-14/auth-system-go/internal/platform/config"
	gomail "github.com/wneessen/go-mail"
)

const sendTimeout = 10 * time.Second

// SMTP sends mail through an SMTP server, opening a connection per message.
type SMTP struct {
	client *gomail.Client
	from   string
}

// NewSMTP builds the client from cfg. It does not connect,
// so a mail outage at startup never stops the application.
func NewSMTP(
	cfg *config.Mail,
) (*SMTP, error) {
	opts := []gomail.Option{
		gomail.WithPort(cfg.Port),
		gomail.WithTimeout(sendTimeout),
	}

	if cfg.TLS == config.MailTLSStartTLS {
		opts = append(opts, gomail.WithTLSPolicy(gomail.TLSMandatory))
	} else {
		opts = append(opts, gomail.WithTLSPolicy(gomail.NoTLS))
	}

	if cfg.Username != "" {
		opts = append(opts,
			gomail.WithSMTPAuth(gomail.SMTPAuthAutoDiscover),
			gomail.WithUsername(cfg.Username),
			gomail.WithPassword(cfg.Password),
		)
	}

	client, err := gomail.NewClient(
		cfg.Host, opts...,
	)
	if err != nil {
		return nil, fmt.Errorf("create smtp client: %w", err)
	}

	return &SMTP{
		client: client,
		from:   cfg.From,
	}, nil
}

// Send delivers message. ctx cancels the attempt; sendTimeout caps each network step.
func (s *SMTP) Send(
	ctx context.Context,
	message Message,
) error {
	msg := gomail.NewMsg()

	if err := msg.From(s.from); err != nil {
		return fmt.Errorf("set sender: %w", err)
	}

	if err := msg.To(message.To); err != nil {
		return fmt.Errorf("set recipient: %w", err)
	}

	msg.Subject(message.Subject)
	msg.SetBodyString(gomail.TypeTextPlain, message.Text)

	if err := s.client.DialAndSendWithContext(ctx, msg); err != nil {
		return fmt.Errorf("send mail: %w", err)
	}

	return nil
}
