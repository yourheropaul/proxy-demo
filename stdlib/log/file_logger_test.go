package log

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

var _ Logger = &FileLogger{}

func TestNewFileLoggerSuccess(t *testing.T) {

	f, err := os.CreateTemp(os.TempDir(), "origin_service_test.*.log")
	require.NoError(t, err)
	require.NotEmpty(t, f)

	stdout, stderr := bytes.Buffer{}, bytes.Buffer{}
	logger, err := NewFileLogger(&stdout, &stderr, f)
	require.NoError(t, err)
	require.NotEmpty(t, logger)

	require.FileExists(t, f.Name())

	// Errors stdErr and file check
	logMsg := "error log"
	logger.Error(logMsg)

	buf := bufio.NewScanner(f)
	for buf.Scan() {
		s := buf.Text()
		require.Contains(t, s, logMsg)
	}

	err = os.Remove(f.Name())
	require.NoError(t, err)

	for _, v := range []struct {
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
		t.Run(v.name, func(t *testing.T) {
			v.buf.Reset()
			if len(v.args) > 0 && v.msg != "" {
				v.fArgs(v.msg, v.args)
				require.Contains(t, v.buf.String(), fmt.Sprintf(v.msg, v.args))
			} else {
				v.f(v.msg)
				require.Contains(t, v.buf.String(), v.msg)
			}

			require.True(t, strings.HasPrefix(v.buf.String(), v.prefix))
		})
	}

}
