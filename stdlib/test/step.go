package test

import (
	"fmt"
	"regexp"

	"github.com/iancoleman/strcase"
)

type (
	Step struct {
		Verb   string
		Action string
	}

	StepNumber int

	StepArguments []string

	Steps []Step

	StepHandlerMap map[*regexp.Regexp][]CallableFunc
)

func (s StepHandlerMap) Add(match string, fns ...CallableFunc) {
	s[regexp.MustCompile(match)] = fns
}

func NewStep(verb, action string) Step {
	return Step{
		Verb:   verb,
		Action: action,
	}
}

func (s Step) String() string {
	return s.Action
}

func (s Step) Desc() string {
	return fmt.Sprintf("%s %s", s.Verb, s.Action)
}

func (s Step) Boilerplate() string {
	fnName := strcase.ToLowerCamel(s.Action)
	return fmt.Sprintf(`
func RegisterSteps(runner *test.Runner) {
	runner.%s("%s", %s)
}

func %s() {
}
`,
		s.Verb,
		s.Action,
		fnName,
		fnName,
	)
}

type ErrNoStepDefined struct {
	step Step
}

func NewErrNoStepDefined(step Step) *ErrNoStepDefined {
	return &ErrNoStepDefined{
		step: step,
	}
}

func (e *ErrNoStepDefined) Error() string {
	return fmt.Sprintf("no step '%s' defined.\n\nBoilerplate:\n%s\n", e.step, e.step.Boilerplate())
}

func (m StepHandlerMap) Handlers(step Step) ([]CallableFunc, StepArguments, error) {
	args := StepArguments{}
	exists := false
	handlers := []CallableFunc{}
	for k, v := range m {
		if k.MatchString(step.String()) {
			matches := k.FindStringSubmatch(step.String())
			args = StepArguments(matches[1:])
			exists = true
			handlers = v
		}
	}
	if !exists {
		return nil, nil, NewErrNoStepDefined(step)
	}
	return handlers, args, nil
}
