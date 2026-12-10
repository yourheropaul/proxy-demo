package log

type NoopLogger struct{}

func (n *NoopLogger) Trace(args ...any)                   {}
func (n *NoopLogger) Tracef(string, ...any)               {}
func (n *NoopLogger) Debug(args ...any)                   {}
func (n *NoopLogger) Debugf(string, ...any)               {}
func (n *NoopLogger) Info(args ...any)                    {}
func (n *NoopLogger) Infof(template string, args ...any)  {}
func (n *NoopLogger) Warn(args ...any)                    {}
func (n *NoopLogger) Warnf(template string, args ...any)  {}
func (n *NoopLogger) Error(args ...any)                   {}
func (n *NoopLogger) Errorf(template string, args ...any) {}

func NewNoopLogger() *NoopLogger {
	return &NoopLogger{}
}
