package notification

import (
	"bytes"

	"github.com/yourheropaul/proxy-demo/stdlib/template"
)

type Message struct {
	Subject     string
	ContentHTML string
	ContentText string
	Attachments []string
}

func NewMessage(subject string, htmlContent, textContent template.Renderer) (*Message, error) {
	htmlBuf, textBuf := bytes.Buffer{}, bytes.Buffer{}

	if err := htmlContent.Render(&htmlBuf); err != nil {
		return nil, err
	}

	if err := textContent.Render(&textBuf); err != nil {
		return nil, err
	}

	return &Message{
		Subject:     subject,
		ContentHTML: htmlBuf.String(),
		ContentText: textBuf.String(),
	}, nil
}

type MessageCreator[T, U template.Renderer] interface {
	Subject() string
	HTML() T
	Plaintext() U
}

func New[T, U template.Renderer](creator MessageCreator[T, U]) (*Message, error) {
	return NewMessage(
		creator.Subject(),
		creator.HTML(),
		creator.Plaintext(),
	)
}
