package mailgun

import (
	"os"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit"
	"github.com/stretchr/testify/require"
	"github.com/yourheropaul/proxy-demo/stdlib/log"
	"github.com/yourheropaul/proxy-demo/stdlib/notification"
)

func Test_AMockClientCanConnectToAMockServer(t *testing.T) {
	t.Skip()
	mg, err := New(Config{
		EmailFromName:    "Tester",
		EmailFromAddress: gofakeit.Email(),
		APIKey:           "abc123",
		APIBase:          "http://localhost:5003",
		SendTimeout:      time.Second,
	})
	require.NoError(t, err)
	require.NotNil(t, mg)

	mock := NewMockClient(log.NewStdioLogger(os.Stdout, os.Stderr), "ws://localhost:5003")
	require.NoError(t, mock.Connect())

	// nolint
	defer mock.Close()

	for i := 0; i < 2; i++ {
		e := gofakeit.Email()
		n := notification.Message{
			Subject:     "delivery test",
			ContentText: "Hello!",
			ContentHTML: "Hello!",
		}

		require.Nil(t, mg.SendEmail(t.Context(), e, &n))
		require.NoError(t, mock.WaitForEmail(e, &n, 1000*time.Millisecond))
	}
}
