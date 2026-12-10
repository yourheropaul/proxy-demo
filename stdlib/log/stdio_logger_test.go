package log

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

var _ Logger = &StdioLogger{}

func Test_AStdioLoggerCanLog(t *testing.T) {
	stdout, stderr := bytes.Buffer{}, bytes.Buffer{}
	logger := NewStdioLogger(&stdout, &stderr)
	require.NotNil(t, logger)

	for _, test := range []struct {
		name string
		buf  *bytes.Buffer

		// inputs
		msg  string
		args []any

		// outputs
		prefix string

		// functions to call
		f     func(args ...any)
		fArgs func(template string, args ...any)
	}{
		{
			name:   "logging info message",
			buf:    &stdout,
			msg:    "info log",
			f:      logger.Info,
			prefix: "INFO:",
		},

		{
			name: "logging info message with template and args",
			buf:  &stdout,
			msg:  "info log %s",
			args: []any{
				"arg1",
			},
			fArgs:  logger.Infof,
			prefix: "INFO:",
		},

		{
			name:   "logging error message",
			buf:    &stderr,
			msg:    "error log",
			f:      logger.Error,
			prefix: "ERROR:",
		},

		{
			name: "logging error message with template and args",
			buf:  &stderr,
			msg:  "error log %s",
			args: []any{
				"error arg1",
			},
			fArgs:  logger.Errorf,
			prefix: "ERROR:",
		},

		{
			name: "logging trace message",
			buf:  &stdout,
			msg:  "trace log",
			f:    logger.Trace,
		},

		{
			name:   "logging warn message",
			buf:    &stdout,
			msg:    "warn log",
			f:      logger.Warn,
			prefix: "WARN:",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			test.buf.Reset()
			if len(test.args) > 0 && test.msg != "" {
				test.fArgs(test.msg, test.args)
				require.Contains(t, test.buf.String(), fmt.Sprintf(test.msg, test.args))
			} else {
				test.f(test.msg)
				require.Contains(t, test.buf.String(), test.msg)
			}

			require.True(t, strings.HasPrefix(test.buf.String(), test.prefix))
		})
	}
}

func Test_AStdioLoggerCanBeRestrictedByVerbosity(t *testing.T) {
	expectedMessages := map[Verbosity][]string{
		Trace:   {"trace"},
		Info:    {"info1", "info2"},
		Warning: {"warning"},
		Error:   {"error1", "error2"},
	}

	for _, verbosity := range VerbosityValues() {
		t.Run(verbosity.String(), func(t *testing.T) {
			output := bytes.Buffer{}
			logger := NewStdioLogger(&output, &output)
			logger.Verbosity = verbosity

			logger.Trace(expectedMessages[Trace][0])
			logger.Info(expectedMessages[Info][0])
			logger.Infof("info2")
			logger.Warn(expectedMessages[Warning][0])
			logger.Error(expectedMessages[Error][0])
			logger.Errorf("error2")

			logContent := output.String()
			test := require.Contains

			for _, v := range VerbosityValues() {
				if v > verbosity {
					test = require.NotContains
				}
				for _, msg := range expectedMessages[v] {
					test(t, logContent, msg)
				}
			}
		})
	}
}
