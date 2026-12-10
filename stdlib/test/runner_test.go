package test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type counterWrapper struct {
	counter int
}

func newCounterWrapper() *counterWrapper {
	return &counterWrapper{}
}

// This is optional
func (w *counterWrapper) Deconstruct() error {
	return nil
}

func mockStepIncrementCounter(w *counterWrapper) error {
	w.counter++
	return nil
}

func mockStepAssertCounterIsLTE1(w *counterWrapper) error {
	if w.counter > 1 {
		return fmt.Errorf("too many")
	}
	return nil
}

var errAlwaysFails = errors.New("always fails")

func mockStepAlwaysFails() error {
	return errAlwaysFails
}

func Test_ItCanRunBasicTests(t *testing.T) {
	runner := NewRunner()

	runner.RegisterConstructors(
		newCounterWrapper,
	)

	runner.RegisterStepHandler("some step", mockStepIncrementCounter)
	runner.RegisterStepHandler("some other step", mockStepAssertCounterIsLTE1)

	t.Run("successful execution", func(t *testing.T) {
		//target := os.Stdout
		target := &bytes.Buffer{}

		require.NoError(t,
			runner.ExecuteExamples(
				t.Context(),
				ParseStoryFile(`
Example: One example
	When some step
	And some other step
	Then some step

Example: This will fail
	When some step
	And some other step
	When some step
`),
				ColourWriterTo(target, StringLoggerFactory(false)),
			),
		)
	})

	t.Run("unsuccessful execution", func(t *testing.T) {
		//target := os.Stdout
		target := &bytes.Buffer{}

		require.Error(t,
			runner.ExecuteExamples(
				t.Context(),
				ParseStoryFile(`
Example: One example
	When some step
	And some other step
	Then some step

Example: This will fail
	When some step
	And some other step
	When some step
	And some other step
	When some step
	And some other step
`),
				ColourWriterTo(target, StringLoggerFactory(false)),
			),
		)
	})
}

func Test_ItCanRunArgumentTests(t *testing.T) {
	runner := NewRunner()
	gotArgs := StepArguments{}
	runner.When(
		"called with (.+)",
		func(args StepArguments) {
			gotArgs = args
		},
	)
	target := &bytes.Buffer{}

	require.NoError(t,
		runner.ExecuteExamples(
			t.Context(),
			ParseStoryFile(`
Example: One example
	When called with my argument
`),
			ColourWriterTo(target, StringLoggerFactory(false)),
		),
	)

	require.Equal(t, gotArgs, StepArguments{"my argument"})
}

func Test_ItCanRunParallelTests(t *testing.T) {
	t.Run("successful execution", func(t *testing.T) {
		runner := NewRunner()

		runner.RegisterStepHandler("some step", mockStepIncrementCounter)
		runner.RegisterStepHandler("some other step", mockStepAssertCounterIsLTE1)
		runner.RegisterStepHandler("this step fails", mockStepAlwaysFails)

		//target := os.Stdout
		target := &bytes.Buffer{}

		require.Nil(t,
			runner.ExecuteExamplesInParallel(
				t.Context(),
				2,
				ParseStoryFile(`
Example: Some A
	When some step
	And some step

Example: Another B
	When some step
	And some other step
	When some step

Example: C
	When some step
	And some other step
	Then some step

Example: D
	When some step
	And some other step
	When some step
	When some step
	When some step
	When some step
	When some step
	When some step

Example: E
	When some step
	When some step
	When some step
	When some step
	When some step
`),
				SummaryWriterTo(target),
			),
		)
	})

	t.Run("unsuccessful execution", func(t *testing.T) {
		runner := NewRunner()
		runner.RegisterStepHandler("some step", mockStepIncrementCounter)
		runner.RegisterStepHandler("some other step", mockStepAssertCounterIsLTE1)
		runner.RegisterStepHandler("this step fails", mockStepAlwaysFails)

		//target := os.Stdout
		target := &bytes.Buffer{}

		examples := ParseStoryFile(`
Example: Success
	When some step

Example: Failure
	When this step fails

Example: Success again
	When some step
`)
		errs := runner.ExecuteExamplesInParallel(
			t.Context(),
			1,
			examples,
			SummaryWriterTo(target),
		)
		require.Len(t, errs, 1)
		require.Equal(t, errs[0], NewExampleError(examples[1], NewStep("when", "this step fails"), errAlwaysFails))
	})
}

func Test_ItTellsTheUserAboutMissingStepHandlers(t *testing.T) {
	runner := NewRunner()
	examples := ParseStoryFile(`
Example: 
	When this doesn't exist
`)
	//target := os.Stdout
	target := &bytes.Buffer{}
	writer := ColourWriterTo(target, StringLoggerFactory(false))()

	err := runner.ExecuteExample(t.Context(), writer, examples[0])
	require.NotNil(t, err)
	require.Errorf(t, err, "no step 'this doesn't exist' defined")
}

type mockDeconstructingDep struct {
	deconstructChan chan struct{}
}

func newMockDeconstructingDep() *mockDeconstructingDep {
	return &mockDeconstructingDep{
		deconstructChan: make(chan struct{}, 1),
	}
}

func (m *mockDeconstructingDep) Deconstruct() error {
	m.deconstructChan <- struct{}{}
	return nil
}

func Test_ItCallsDeconstructOnDependenciesAfterExecutingExamples(t *testing.T) {
	runner := NewRunner()
	examples := ParseStoryFile(`
Example: 
	Given this uses a dep
`)
	//target := os.Stdout
	target := &bytes.Buffer{}
	writer := ColourWriterTo(target, StringLoggerFactory(false))

	dep := newMockDeconstructingDep()
	runner.RegisterConstructors(Constructor(dep))

	runner.Given(
		"this uses a dep",
		func(m *mockDeconstructingDep) error {
			return nil
		},
	)

	err := runner.ExecuteExamples(t.Context(), examples, writer)
	require.NoError(t, err)

	select {
	case <-dep.deconstructChan:
		// Success

	case <-time.After(1 * time.Millisecond):
		t.Fatalf("timeout waiting for Deconstruct() to be called")
	}
}

func Test_ItCallsDeconstructOnDependenciesAfterACancelledContext(t *testing.T) {
	runner := NewRunner()
	examples := ParseStoryFile(`
Example: 
	Given this uses a dep
`)
	//target := os.Stdout
	target := &bytes.Buffer{}
	writer := ColourWriterTo(target, StringLoggerFactory(false))

	dep := newMockDeconstructingDep()
	runner.RegisterConstructors(Constructor(dep))

	runner.Given(
		"this uses a dep",
		func(m *mockDeconstructingDep) error {
			return nil
		},
	)

	ctx, cancel := context.WithCancel(t.Context())
	require.NotNil(t, cancel)
	// Wait for the task to start, then cancel.
	// If we don't do this, there'll be nothing to
	// deconstruct.
	go func() {
		time.Sleep(1 * time.Millisecond)
		cancel()
	}()

	err := runner.ExecuteExamples(ctx, examples, writer)
	require.NoError(t, err)

	select {
	case <-dep.deconstructChan:
		// Success

	case <-time.After(10 * time.Millisecond):
		t.Fatalf("timeout waiting for Deconstruct() to be called")
	}
}
