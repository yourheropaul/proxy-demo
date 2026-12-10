package config

import (
	"context"
	"path/filepath"
	"time"

	"github.com/sgtdi/fswatcher"
)

func Stream[T any](path string) (<-chan *T, <-chan error, error) {
	w, err := fswatcher.New(
		fswatcher.WithPath(filepath.Dir(path)),
		fswatcher.WithIncRegex(filepath.Base(path)),
		fswatcher.WithCooldown(200*time.Millisecond),
	)
	if err != nil {
		return nil, nil, err
	}

	tChan := make(chan *T)
	errChan := make(chan error)

	ctx := context.Background()
	go func() {
		if err := w.Watch(ctx); err != nil {
			errChan <- err
		}
	}()

	handle := func() {
		c, err := Read[T](path)
		switch err {
		case nil:
			tChan <- c
		default:
			errChan <- err
		}
	}

	go func() {
		for range w.Events() {
			// Wait in case the file was renamed
			time.Sleep(50 * time.Millisecond)
			handle()
		}
	}()

	go handle()

	return tChan, errChan, nil
}
