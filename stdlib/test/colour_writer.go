package test

import (
	"fmt"
	"io"

	"github.com/gosuri/uilive"
)

type ColourWriter struct {
	logger LoggerIterator
	*uilive.Writer
	ex     Example
	status []Status
}

func ColourWriterTo(target io.Writer, loggerFactory LoggerIteratorFactory) WriterFactoryFunc {
	return func() Writer {
		writer := uilive.New()
		writer.Out = target
		writer.Start()
		return &ColourWriter{
			logger: loggerFactory(),
			Writer: writer,
		}
	}
}

func (w *ColourWriter) WriteExample(ex Example, status []Status) {
	w.ex = ex
	w.status = status
	w.redraw()
}

func (w *ColourWriter) redraw() {
	fmt.Fprintln(w, magenta(fmt.Sprintf("\nExample: %s\n", w.ex.Name)))

	for i, step := range w.ex.Steps {
		fn := cyan
		switch w.status[i] {
		case Complete:
			fn = green
		case Active:
			fn = yellow
		case Failed:
			fn = red
		}
		// nolint
		fmt.Fprint(w, white(step.Verb+" "))
		fmt.Fprintln(w, fn(step.Action))
	}

	fmt.Fprintln(w)

	for log := range w.logger.Iterator() {
		fmt.Fprintln(w, white(log))
	}

	w.Flush()
}

func (w *ColourWriter) WriteError(strs ...any) {
	fmt.Fprintln(w, red(strs...))
}

func (w *ColourWriter) Logf(str string, args ...any) {
	w.logger.Logf(str, args...)
	w.redraw()
}
