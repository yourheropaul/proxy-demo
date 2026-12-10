package redis

import (
	"fmt"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func Test_ItReturnsATimeoutErrorWhenTheServerDoesntRespond(t *testing.T) {
	address := fmt.Sprintf("127.0.0.1:%d", findFreePort(t))
	l, err := net.Listen("tcp", address)
	require.Nil(t, err)

	requestChan := make(chan struct{}, 1)

	go func() {
		_, err := l.Accept()
		require.Nil(t, err)
		requestChan <- struct{}{}
		select {}
	}()

	cfg := ClientConfig{
		URL:                "redis://" + address,
		InitialPingTimeout: 200 * time.Millisecond,
	}

	s, err := NewClient(cfg)
	require.Equal(t, ErrConnectionTimeout, err)
	require.Nil(t, s)

	require.Equal(t, 1, len(requestChan))
}

func Test_ItCanSkipTheInitialPingWhenConfigured(t *testing.T) {
	address := fmt.Sprintf("127.0.0.1:%d", findFreePort(t))
	l, err := net.Listen("tcp", address)
	require.Nil(t, err)

	requestChan := make(chan struct{}, 1)

	go func() {
		_, err := l.Accept()
		require.Nil(t, err)
		requestChan <- struct{}{}
		select {}
	}()

	cfg := ClientConfig{
		URL:                "redis://" + address,
		InitialPingTimeout: 200 * time.Millisecond,
		SkipInitialPing:    true,
	}

	s, err := NewClient(cfg)
	require.NoError(t, err)
	require.NotNil(t, s)

	require.Equal(t, 0, len(requestChan))
}

func findFreePort(t *testing.T) int {
	addr, err := net.ResolveTCPAddr("tcp", "localhost:0")
	require.Nil(t, err)

	l, err := net.ListenTCP("tcp", addr)
	require.Nil(t, err)
	// nolint
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}
