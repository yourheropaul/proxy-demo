package notification

import "context"

type EmailSender interface {
	SendEmail(recipient string, info *Message) error
	SendEmailWithContext(ctx context.Context, recipient string, info *Message) error
}
