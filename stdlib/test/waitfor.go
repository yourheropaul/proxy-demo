package test

import (
	"sync"
	"testing"
	"time"
)

func WaitFor[T any](t *testing.T, ch <-chan T, timeout time.Duration, desc string) (output T) {
	select {
	case ret := <-ch:
		return ret

	case <-time.After(timeout):
		t.Fatalf("timeout waiting for %s", desc)
	}

	return
}

func WaitForGroup(t *testing.T, wg *sync.WaitGroup, timeout time.Duration, desc string) {
	c := make(chan struct{})
	go func() {
		defer close(c)
		wg.Wait()
	}()
	WaitFor(t, c, timeout, desc)
}
