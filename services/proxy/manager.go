package proxy

import (
	"errors"
	"fmt"
)

var ErrNoEntryFound = errors.New("no entry found")

type Manager[T any] map[string]T

type Identifier interface {
	ID() string
}

type StringIdentifier struct {
	IDString string `yaml:"id"`
}

func (s StringIdentifier) ID() string {
	return s.IDString
}

type ManagerConfigFn[C Identifier, T any] func(C) (T, error)

type NewManagerFunc[C Identifier, T any] func([]C) (Manager[T], error)

func CreateManager[C Identifier, T any](cfgFn ManagerConfigFn[C, T]) NewManagerFunc[C, T] {
	return func(cfgs []C) (Manager[T], error) {
		output := Manager[T]{}
		for i, cfg := range cfgs {
			if cfg.ID() == "" {
				return nil, fmt.Errorf("entry %d doesn't have an ID", i)
			}
			instance, err := cfgFn(cfg)
			if err != nil {
				return output, err
			}
			output[cfg.ID()] = instance
		}
		return output, nil
	}
}

func (m Manager[T]) Entry(id string) (output T, _ error) {
	e, ok := m[id]
	if !ok {
		return output, ErrNoEntryFound
	}

	return e, nil
}
