package test

import (
	"fmt"
	"iter"
	"time"
)

type (
	Logger interface {
		Logf(str string, args ...any)
	}

	LoggerIterator interface {
		Logger
		Iterator() iter.Seq[string]
	}

	LoggerIteratorFactory func() LoggerIterator
)

type StringLogger struct {
	logs []string
}

func NewStringLogger() *StringLogger {
	return &StringLogger{}
}

func StringLoggerFactory(enabled bool) LoggerIteratorFactory {
	return func() LoggerIterator {
		if enabled {
			return NewStringLogger()
		}
		return &NoOpLogger{}
	}
}

func (w *StringLogger) Logf(str string, args ...any) {
	parsed := fmt.Sprintf(str, args...)
	w.logs = append(w.logs, fmt.Sprintf("%s %s", time.Now().Format(time.RFC3339), parsed))
}

func (w *StringLogger) Iterator() iter.Seq[string] {
	return func(yield func(string) bool) {
		for _, v := range w.logs {
			if !yield(v) {
				return
			}
		}
	}
}

type LogWrapper struct {
	base Logger
	tag  string
}

func WrapLogger(base Logger, tag string) Logger {
	return &LogWrapper{
		base: base,
		tag:  tag,
	}
}

func (l *LogWrapper) Logf(str string, args ...any) {
	l.base.Logf(fmt.Sprintf("[%s] ", l.tag)+str, args...)
}

type NoOpLogger struct{}

func (n *NoOpLogger) Logf(str string, args ...any) {}
func (n *NoOpLogger) Iterator() iter.Seq[string] {
	return func(yield func(string) bool) {}
}
