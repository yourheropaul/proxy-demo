package test

import (
	"fmt"
	"io"
)

type DebugWriter struct {
	logger LoggerIterator
}

func DebugWriterTo(target io.Writer, loggerFactory LoggerIteratorFactory) WriterFactoryFunc {
	return func() Writer {
		return &DebugWriter{
			logger: loggerFactory(),
		}
	}
}

func (w *DebugWriter) WriteExample(ex Example, status []Status) {
	fmt.Println("--", ex, status)
}

func (w *DebugWriter) WriteError(strs ...any) {
	fmt.Println(strs...)
}

func (w *DebugWriter) Logf(str string, args ...any) {
	fmt.Println(fmt.Sprintf(str, args...))
}
