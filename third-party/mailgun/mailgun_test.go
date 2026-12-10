package mailgun

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/yourheropaul/proxy-demo/stdlib/notification"
)

func Test_AMailgunInstanceCanSendEmail(t *testing.T) {
	t.Skip()

	mg, err := New(Config{
		EmailFromName:    "Tester",
		EmailFromAddress: "no-reply@exanoke.com",
		APIKey:           "abc123",
		APIBase:          "http://localhost:5003",
		SendTimeout:      time.Second,
	})
	require.NoError(t, err)
	require.NotNil(t, mg)

	require.Nil(t, mg.SendEmail(
		t.Context(),
		"pmf@ritualsutdio.net",
		&notification.Message{
			Subject:     "delivery test",
			ContentHTML: "Hello!",
		},
	))
}
