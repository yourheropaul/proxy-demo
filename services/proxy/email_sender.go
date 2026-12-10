package proxy

import (
	"context"
	"fmt"

	"github.com/yourheropaul/proxy-demo/stdlib/notification"
	"github.com/yourheropaul/proxy-demo/third-party/mailgun"
)

//go:generate go run github.com/dmarkham/enumer -type=EmailSenderType -json -text -yaml -transform=snake
type EmailSenderType int

const (
	Mailgun EmailSenderType = iota
)

type (
	EmailSenderConfig struct {
		StringIdentifier `yaml:",inline"`
		Type             EmailSenderType `yaml:"type"`
		Mailgun          mailgun.Config  `yaml:"mailgun"`
	}

	EmailSender interface {
		SendEmail(ctx context.Context, recipient string, info *notification.Message) error
	}
)

var NewEmailSenderManager = CreateManager(NewEmailSender)

func NewEmailSender(cfg EmailSenderConfig) (EmailSender, error) {
	if cfg.Type != Mailgun {
		return nil, fmt.Errorf("only mailgun is supported")
	}

	return mailgun.New(cfg.Mailgun)
}
