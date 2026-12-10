package e2e

import (
	"fmt"

	"github.com/yourheropaul/proxy-demo/stdlib/log"
	"github.com/yourheropaul/proxy-demo/stdlib/test"
)

var _ log.Logger = &Logger{}

type Logger struct {
	l test.Logger
}

func WrapLogger(l test.Logger, name string) *Logger {
	return &Logger{
		l: test.WrapLogger(l, name),
	}
}

func (l *Logger) Logf(str string, args ...any)   { l.l.Logf(str, args...) }
func (l *Logger) Trace(args ...any)              { l.l.Logf(fmt.Sprintln(args...)) }
func (l *Logger) Tracef(str string, args ...any) { l.l.Logf(str, args) }
func (l *Logger) Debug(args ...any)              { l.l.Logf(fmt.Sprintln(args...)) }
func (l *Logger) Debugf(str string, args ...any) { l.l.Logf(str, args) }
func (l *Logger) Info(args ...any)               { l.l.Logf(fmt.Sprintln(args...)) }
func (l *Logger) Infof(str string, args ...any)  { l.l.Logf(str, args) }
func (l *Logger) Warn(args ...any)               { l.l.Logf(fmt.Sprintln(args...)) }
func (l *Logger) Warnf(str string, args ...any)  { l.l.Logf(str, args) }
func (l *Logger) Error(args ...any)              { l.l.Logf(fmt.Sprintln(args...)) }
func (l *Logger) Errorf(str string, args ...any) { l.l.Logf(str, args) }
