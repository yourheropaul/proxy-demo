package test

import (
	"fmt"
	"io"
	"os"
	"reflect"
	"strings"
	"time"

	"github.com/gosuri/uilive"
)

type (
	SummaryWriter struct {
		*uilive.Writer
		examples   []exampleSummary
		updateChan chan struct{}
		logs       []string
	}

	exampleSummary struct {
		example       Example
		status        Status
		stepCount     int
		stepsComplete int
	}
)

func NewSummaryWriter(workers int) ParallelWriter {
	return SummaryWriterTo(os.Stdout)(workers)
}

func SummaryWriterTo(target io.Writer) ParallelWriterFactoryFunc {
	return func(workers int) ParallelWriter {
		writer := uilive.New()
		writer.RefreshInterval = time.Hour
		writer.Out = target
		writer.Start()
		w := &SummaryWriter{
			Writer:     writer,
			examples:   []exampleSummary{},
			updateChan: make(chan struct{}, workers),
		}

		go func() {
			for range w.updateChan {
				w.update()
			}
		}()

		return w
	}
}

func (w *SummaryWriter) ForExample(ex Example) {
	w.examples = append(w.examples, exampleSummary{
		example:   ex,
		status:    Pending,
		stepCount: len(ex.Steps),
	})
}

func (w *SummaryWriter) WriteExample(ex Example, status []Status) {
	completed := 0
	failed := 0
	for _, j := range status {
		switch j {
		case Complete:
			completed++

		case Failed:
			failed++
		}
	}

	for i := 0; i < len(w.examples); i++ {
		if !reflect.DeepEqual(w.examples[i].example, ex) {
			continue
		}

		w.examples[i].stepsComplete = completed

		if failed > 0 {
			w.examples[i].status = Failed
		} else if w.examples[i].stepsComplete == w.examples[i].stepCount {
			w.examples[i].status = Complete
		}
	}

	w.updateChan <- struct{}{}
}

func (w *SummaryWriter) update() {
	fmt.Fprintf(w, "%d examples\n", len(w.examples))
	for _, e := range w.examples {
		fn := cyan
		stepDesc := ""

		switch e.status {
		case Complete:
			fn = green
			stepDesc = green("[passed]")

		case Failed:
			fn = red
			stepDesc = red("[failed]")

		default:
			index := max(0, e.stepsComplete-1)
			stepDesc = e.example.Steps[index].Desc()
		}

		dots := green(
			strings.Repeat(".", e.stepsComplete),
		) + cyan(
			strings.Repeat(".", e.stepCount-e.stepsComplete),
		)

		fmt.Fprintf(w.Newline(),
			"- %s%s %s\n",
			fn(e.example.String()),
			dots,
			stepDesc,
		)
	}

	for _, log := range w.logs {
		fmt.Fprintln(w, magenta("- "+log))
	}
	w.Flush()
}

func (w *SummaryWriter) WriteError(strs ...any) {
	fmt.Fprintln(w, red(strs...))
}

func (w *SummaryWriter) Logf(str string, args ...any) {
	w.logs = append(w.logs, fmt.Sprintf(str, args...))
}

func (w *SummaryWriter) Stop() {
	w.update()
	w.Writer.Stop()
}
