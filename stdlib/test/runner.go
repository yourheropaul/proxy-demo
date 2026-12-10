package test

import (
	"context"
	"sync"
)

type Runner struct {
	Constructors []ConstructorFunc
	Examples     []Example
	StepHandlers StepHandlerMap
}

func NewRunner() *Runner {
	return &Runner{
		StepHandlers: StepHandlerMap{},
	}
}

func (r *Runner) RegisterConstructors(fns ...ConstructorFunc) {
	r.Constructors = append(r.Constructors, fns...)
}

func (r *Runner) RegisterStepHandler(path string, fns ...CallableFunc) {
	r.StepHandlers.Add(path, fns...)
}

func (r *Runner) Given(path string, fn ...CallableFunc) {
	r.RegisterStepHandler(path, fn...)
}

func (r *Runner) When(path string, fn ...CallableFunc) {
	r.RegisterStepHandler(path, fn...)
}

func (r *Runner) Then(path string, fn ...CallableFunc) {
	r.RegisterStepHandler(path, fn...)
}

func (r *Runner) ExecuteExample(ctx context.Context, writer Writer, ex Example) error {
	stepStatuses := make([]Status, len(ex.Steps))

	graph, err := NewGraph(
		append(
			r.Constructors,
			Constructor(ctx),
			Constructor(ex),
			Constructor(writer.(Logger)),
		)...,
	)
	if err != nil {
		return err
	}

	defer func() {
		writer.WriteExample(ex, stepStatuses)

		if errs := graph.Deconstruct(); len(errs) > 0 {
			writer.WriteError("After example error: "+ex.Name+": failed to deconstruct world: ", errs)
		}
	}()

	stepChan := make(chan Step)
	go func() {
		for _, step := range ex.Steps {
			stepChan <- step
		}
		close(stepChan)
	}()

	i := 0

	for {
		select {
		case <-ctx.Done():
			return nil

		case step, ok := <-stepChan:
			if !ok {
				return nil
			}

			stepStatuses[i] = Active
			writer.WriteExample(ex, stepStatuses)

			handlers, args, err := r.StepHandlers.Handlers(step)

			if err != nil {
				stepStatuses[i] = Failed
				writer.WriteExample(ex, stepStatuses)
				return err
			}

			graph.setValue(StepNumber(i))
			graph.setValue(step)
			graph.setValue(args)

			for _, handler := range handlers {
				if err = graph.callErrorFunc(handler); err != nil {
					stepStatuses[i] = Failed
					writer.WriteExample(ex, stepStatuses)
					return NewExampleError(ex, step, err)
				}
			}
			stepStatuses[i] = Complete
			i++
		}
	}
}

func (r *Runner) ExecuteExamples(ctx context.Context, exs []Example, writerFunc WriterFactoryFunc) error {
	for _, ex := range exs {
		writer := writerFunc()
		err := r.ExecuteExample(ctx, writer, ex)
		if stopper, ok := writer.(Stopper); ok {
			stopper.Stop()
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *Runner) ExecuteExamplesInParallel(ctx context.Context, workers int, exs []Example, writerFunc ParallelWriterFactoryFunc) (errs []error) {
	jobsChan := make(chan Example, len(exs))
	errChan := make(chan error, len(exs))

	wg := sync.WaitGroup{}
	writer := writerFunc(workers)
	if stopper, ok := writer.(Stopper); ok {
		defer stopper.Stop()
	}

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(id int, examples <-chan Example) {
			defer wg.Done()
			for example := range examples {
				writer.ForExample(example)
				if err := r.ExecuteExample(ctx, writer, example); err != nil {
					errChan <- err
				}
			}
		}(i, jobsChan)
	}

	for _, ex := range exs {
		jobsChan <- ex
	}
	close(jobsChan)

	wg.Wait()
	close(errChan)

	for err := range errChan {
		errs = append(errs, err)
	}

	return
}
