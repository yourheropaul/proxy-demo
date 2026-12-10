package test

import (
	"net"
	"testing"
)

func FreePort(t *testing.T) (port int) {
	a, err := net.ResolveTCPAddr("tcp", "localhost:0")
	if err != nil {
		t.Fatalf("freePort: %s", err)
		return 0
	}

	l, err := net.ListenTCP("tcp", a)
	if err != nil {
		t.Fatalf("freePort: %s", err)
		return 0
	}

	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}
