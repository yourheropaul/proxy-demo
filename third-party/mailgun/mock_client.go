package mailgun

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/gorilla/websocket"
	"github.com/yourheropaul/proxy-demo/stdlib/log"
	"github.com/yourheropaul/proxy-demo/stdlib/notification"
	"github.com/yourheropaul/proxy-demo/stdlib/slice"
)

type (
	MockClient struct {
		url      string
		stopChan chan struct{}
		dataChan chan MockEmail
		Messages []MockEmail
		log      log.Logger
	}

	MockEmail struct {
		From    []string `json:"from"`
		HTML    []string `json:"html"`
		Subject []string `json:"subject"`
		Text    []string `json:"text"`
		To      []string `json:"to"`
	}

	MockPayload struct {
		Action string          `json:"action"`
		Data   json.RawMessage `json:"data"`
	}
)

func NewMockClient(log log.Logger, url string) *MockClient {
	return &MockClient{
		url:      url + "/ws",
		stopChan: make(chan struct{}),
		dataChan: make(chan MockEmail),
		log:      log,
	}
}

func (m *MockClient) Connect() error {
	c, _, err := websocket.DefaultDialer.Dial(m.url, nil)
	if err != nil {
		return err
	}
	go func() {
		// nolint
		defer c.Close()
		for {
			_, message, err := c.ReadMessage()
			if err != nil {
				return
			}
			payload := MockPayload{}
			if err := json.Unmarshal(message, &payload); err != nil {
				return
			}

			switch payload.Action {
			case "sync":
				var data map[string]MockEmail
				if err := json.Unmarshal(payload.Data, &data); err != nil {
					return
				}
				for _, v := range data {
					m.Messages = append(m.Messages, v)
					m.dataChan <- v
				}

			case "add":
				var data MockEmail
				if err := json.Unmarshal(payload.Data, &data); err != nil {
					return
				}

				m.dataChan <- data
			}

		}
	}()

	go func() {
		<-m.stopChan
		// nolint
		c.Close()
	}()
	return nil
}

func (m *MockClient) Close() error {
	m.stopChan <- struct{}{}
	return nil
}

func (m *MockClient) Drain() {
L:
	for {
		select {
		case <-m.dataChan:
		default:
			break L
		}
	}
}

func (m *MockClient) WaitForEmail(recipient string, expected *notification.Message, timeout time.Duration) error {
	timeoutCh := time.After(timeout)

	for {
		select {
		case <-timeoutCh:
			return fmt.Errorf("timeout waiting for email")

		case received, ok := <-m.dataChan:
			if !ok {
				return fmt.Errorf("message chan closed")
			}
			if !slice.Contains(received.To, recipient) {
				m.log.Debug("recipient not matched", received.To, recipient)
				break
			}
			if !slice.Contains(received.Subject, expected.Subject) {
				m.log.Debug("subject not matched", received.Subject, expected.Subject)
				break
			}
			if !slice.Contains(received.Text, expected.ContentText) {
				m.log.Debug("text content not matched", received.Text, expected.ContentText)
				break
			}
			if !slice.Contains(received.HTML, expected.ContentHTML) {
				m.log.Debug("HTML content not matched", received.HTML, expected.ContentHTML)
				break
			}
			return nil
		}
	}
}
