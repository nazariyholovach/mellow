package emailer

import (
	"bytes"
	"context"
	"fmt"

	"github.com/resend/resend-go/v4"
)

type Config struct {
	APIKey string
	From   string
}

type Sender struct {
	client *resend.Client
	from   string
}

func NewSender(cfg Config) *Sender {
	return &Sender{
		client: resend.NewClient(cfg.APIKey),
		from:   cfg.From,
	}
}

type Message struct {
	To       string
	Template string
	Data     any
}

func (s *Sender) Send(ctx context.Context, msg Message) error {
	tmpl, ok := templates[msg.Template]
	if !ok {
		return fmt.Errorf("%w: %q", errUnknownTemplate, msg.Template)
	}

	var body bytes.Buffer
	if err := tmpl.HTML.Execute(&body, msg.Data); err != nil {
		return fmt.Errorf("render template: %w", err)
	}

	_, err := s.client.Emails.SendWithContext(ctx, &resend.SendEmailRequest{
		From:    s.from,
		To:      []string{msg.To},
		Subject: tmpl.Subject,
		Html:    body.String(),
	})
	return err
}
