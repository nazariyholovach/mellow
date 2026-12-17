package emailer

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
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
		client: resend.NewCustomClient(&http.Client{Timeout: 5 * time.Second}, strings.Trim(strings.TrimSpace(cfg.APIKey), "'")),
		from:   cfg.From,
	}
}

func (s *Sender) Send(ctx context.Context, to kernel.Email, template string, data any) error {
	tmpl, ok := templates[template]
	if !ok {
		return fmt.Errorf("%w: %q", errUnknownTemplate, template)
	}

	var body bytes.Buffer
	if err := tmpl.HTML.Execute(&body, data); err != nil {
		return fmt.Errorf("render template: %w", err)
	}

	_, err := s.client.Emails.SendWithContext(ctx, &resend.SendEmailRequest{
		From:    s.from,
		To:      []string{to.String()},
		Subject: tmpl.Subject,
		Html:    body.String(),
	})
	return err
}
