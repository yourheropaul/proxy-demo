package mailgun

import (
	"context"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"github.com/mailgun/mailgun-go/v5"
	"github.com/yourheropaul/proxy-demo/stdlib/notification"
)

type Config struct {
	EmailFromName    string        `yaml:"from-name" env:"EMAIL_FROM_NAME" env-default:"LibSD" env-description:"From-name for magic link emails"`
	EmailFromAddress string        `yaml:"from-address" env:"EMAIL_FROM_ADDRESS"`
	APIKey           string        `yaml:"api-key" env:"API_KEY" env-description:"Mailgun API key"`
	APIBase          string        `yaml:"api-base" env:"API_BASE" env-description:"Mailgun API BASE"`
	SendTimeout      time.Duration `yaml:"send-timeout" env-default:"10s"`
}

type Mailgun struct {
	service     *mailgun.Client
	sender      mail.Address
	sendTimeout time.Duration
}

func New(config Config) (*Mailgun, error) {
	mg := mailgun.NewMailgun(config.APIKey)

	if config.APIBase != "" {
		if err := mg.SetAPIBase(config.APIBase); err != nil {
			return nil, err
		}
	}

	return &Mailgun{
		service: mg,
		sender: mail.Address{
			Name:    config.EmailFromName,
			Address: config.EmailFromAddress,
		},
		sendTimeout: config.SendTimeout,
	}, nil
}

func (m *Mailgun) SendEmail(ctx context.Context, recipient string, info *notification.Message) error {
	_, domain, err := parseEmail(m.sender.Address)
	if err != nil {
		return err
	}
	message := mailgun.NewMessage(
		domain,
		m.sender.String(),
		info.Subject,
		info.ContentText,
		recipient,
	)

	message.SetHTML(info.ContentHTML)

	for _, attachment := range info.Attachments {
		message.AddAttachment(attachment)
	}

	_, err = m.service.Send(ctx, message)
	return err
}

func parseEmail(email string) (username, domain string, _ error) {
	at := strings.LastIndex(email, "@")
	if at == -1 {
		return "", "", fmt.Errorf("invalid email address: %s", email)
	}

	username, domain = email[:at], email[at+1:]
	return
}
