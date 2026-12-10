package test

import (
	"fmt"
	"reflect"
	"runtime"

	orderedmap "github.com/wk8/go-ordered-map/v2"
)

type ConstructorFunc any
type CallableFunc any

func Constructor[T any](val T) func() T {
	return func() T {
		return val
	}
}

func NonConstructor[T any](val T) func() (T, error) {
	typ := reflect.TypeOf(val)
	return func() (T, error) {
		return val, fmt.Errorf("%s can not be constructed automatically", typ)
	}
}

type Graph struct {
	constructors map[reflect.Type]ConstructorFunc
	values       *orderedmap.OrderedMap[reflect.Type, reflect.Value]
}

type Deconstructer interface {
	Deconstruct() error
}

func NewGraph(constructors ...ConstructorFunc) (*Graph, error) {
	g := &Graph{
		constructors: map[reflect.Type]ConstructorFunc{},
		values:       orderedmap.New[reflect.Type, reflect.Value](),
	}

	for _, constructor := range constructors {
		if err := g.addConstructor(constructor); err != nil {
			return nil, err
		}
	}

	return g, nil
}

func (g *Graph) addConstructor(fn ConstructorFunc) error {
	typ := reflect.TypeOf(fn)
	if typ.Kind() != reflect.Func {
		return fmt.Errorf("not a func")
	}

	if typ.NumOut() == 0 {
		return fmt.Errorf("constructor must return a value")
	}

	if typ.NumOut() > 2 {
		return fmt.Errorf("constructor must only return a value and an error")
	}

	if _, exists := g.constructors[typ.Out(0)]; exists {
		return fmt.Errorf("constructor type %s already registered", typ.Out(0))
	}

	if err := g.assertNoDependencyCycles(fn); err != nil {
		return err
	}

	g.constructors[typ.Out(0)] = fn

	return nil
}

func (g *Graph) setValue(input any) {
	g.values.Set(reflect.TypeOf(input), reflect.ValueOf(input))
}

func (g *Graph) assertNoDependencyCycles(fn ConstructorFunc) error {
	val := reflect.ValueOf(fn)
	if val.Type().Kind() != reflect.Func {
		return fmt.Errorf("not a func")
	}

	typ := val.Type()
	out := typ.Out(0)

	if err := g.assetNoFuncHasConflict(val, refectTypeFuncInputs(typ), out); err != nil {
		return err
	}

	return nil
}

/*
A depdendency conflict is determined by any other function having
an input that's an output to a callable func, and an output that's
an input to that same func.
*/
func (g *Graph) assetNoFuncHasConflict(root reflect.Value, inputs []reflect.Type, output reflect.Type) error {
	for result, fn := range g.constructors {
		val := reflect.ValueOf(fn)
		t := val.Type()
		hasAnyDeps := sliceContains(refectTypeFuncInputs(t), output)
		hasAnyOutputs := sliceContains(inputs, result)

		if hasAnyDeps && hasAnyOutputs {
			return fmt.Errorf("%s: dependency cycle with %s", functionName(root), functionName(val))
		}
	}

	return nil
}

func refectTypeFuncInputs(typ reflect.Type) []reflect.Type {
	inputs := []reflect.Type{}
	for i := 0; i < typ.NumIn(); i++ {
		inputs = append(inputs, typ.In(i))
	}
	return inputs
}

func sliceContains[T comparable](s []T, e T) bool {
	for _, a := range s {
		if a == e {
			return true
		}
	}
	return false
}

func functionName(i reflect.Value) string {
	return runtime.FuncForPC(i.Pointer()).Name()
}

func (g *Graph) call(fn CallableFunc) (outputs []any, _ error) {
	val := reflect.ValueOf(fn)
	typ := val.Type()

	if typ.Kind() != reflect.Func {
		return outputs, fmt.Errorf("not a func")
	}
	args := []reflect.Value{}

	for i := 0; i < typ.NumIn(); i++ {
		if value, exists := g.values.Get(typ.In(i)); exists {
			args = append(args, value)
			continue
		}

		val, err := g.value(typ.In(i))
		if err != nil {
			return outputs, err
		}

		g.values.Set(typ.In(i), val)
		args = append(args, val)
	}

	rawOutputs := val.Call(args)

	if len(rawOutputs) > 0 {
		lastOutput := rawOutputs[len(rawOutputs)-1]
		errorInterface := reflect.TypeOf((*error)(nil)).Elem()
		if lastOutput.Type().Implements(errorInterface) {
			if !lastOutput.IsNil() {
				return outputs, lastOutput.Interface().(error)
			}
			rawOutputs = rawOutputs[:len(rawOutputs)-1]

		}
	}

	for _, rawOutput := range rawOutputs {
		outputs = append(outputs, rawOutput.Interface())
	}

	return outputs, nil
}

func (g *Graph) value(typ reflect.Type) (reflect.Value, error) {
	if value, exists := g.values.Get(typ); exists {
		return value, nil
	}

	constructor, exists := g.constructors[typ]
	if exists {
		return g.valueFromConstructor(constructor)
	}

	return g.newValue(typ)
}

func (g *Graph) valueFromConstructor(constructor CallableFunc) (reflect.Value, error) {
	cons, err := g.call(constructor)
	if err != nil {
		return reflect.Value{}, err
	}

	switch len(cons) {
	case 0:
		return reflect.Value{}, fmt.Errorf("expected at least one constructor return value")

	case 1:
		return reflect.ValueOf(cons[0]), nil

	case 2:
		if cons[1] != nil {
			err, ok := cons[1].(error)
			if !ok {
				return reflect.Value{}, fmt.Errorf("expected second constructor return to be an error type")
			}

			if err != nil {
				return reflect.Value{}, fmt.Errorf("constructor function failed: %w", err)
			}
		}

		return reflect.ValueOf(cons[0]), nil

	default:
		return reflect.Value{}, fmt.Errorf("expected one or two return values fron constructor")
	}
}

func (g *Graph) newValue(typ reflect.Type) (output reflect.Value, err error) {
	if typ.Kind() != reflect.Pointer {
		return output, fmt.Errorf("can't automatically create value for %s; use a constructor", typ)
	}

	typ = typ.Elem()
	output = reflect.New(typ)

	return
}

func (g *Graph) callErrorFunc(fn CallableFunc) (outcome error) {
	outputs, err := g.call(fn)
	if err != nil {
		return err
	}

	for _, output := range outputs {
		g.setValue(output)
	}

	return
}

func (g *Graph) Deconstruct() (output []error) {
	for _, value := range g.values.FromNewest() {
		d, ok := value.Interface().(Deconstructer)
		if !ok {
			continue
		}

		if err := d.Deconstruct(); err != nil {
			output = append(output, err)
		}

	}
	return
}
