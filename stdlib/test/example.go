package test

import (
	"fmt"
	"regexp"
)

type Example struct {
	Name  string
	Steps Steps
}

func (e Example) String() string {
	return e.Name
}

func NewExampleError(example Example, step Step, err error) error {
	return fmt.Errorf("%s :: %s: %w", example.Name, step, err)
}

type FilterFunc[T any] func(T) bool

func ByStringer[T fmt.Stringer](exp string) FilterFunc[T] {
	re := regexp.MustCompile(exp)
	return func(input T) bool {
		return re.MatchString(input.String())
	}
}

func FilterExamples(inputs []Example, fn FilterFunc[Example]) (outputs []Example) {
	for _, input := range inputs {
		if fn(input) {
			outputs = append(outputs, input)
		}
	}
	return
}
