package test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func mockConstructorFunc() (int, error) {
	return 56, nil
}

func mockConstructorFunc2(i int) (float64, error) {
	return float64(i), nil
}

func mockStepFunc(i int, f float64) error {
	return nil
}

type mockThing struct {
	a int
}

func mockThingFunc(t *testing.T) {}

func mockCallFn(t *testing.T, thing *mockThing, i int, b *[]int) {
	thing.a++
	require.Equal(t, 56, i)
}

func Test_TheGraphCanHandleConstructors(t *testing.T) {
	g, err := NewGraph(
		mockConstructorFunc,
		Constructor(t),
	)

	require.NoError(t, err)

	require.Error(t, g.addConstructor(mockConstructorFunc))

	require.NoError(t, g.addConstructor(mockConstructorFunc2))

	_, err = g.call(mockStepFunc)
	require.NoError(t, err)

	_, err = g.call(mockCallFn)
	require.NoError(t, err)
}

func Test_TheGraphCanHandleNonConstructors(t *testing.T) {
	g, err := NewGraph(
		NonConstructor(t),
	)
	require.NoError(t, err)
	_, err = g.call(mockThingFunc)
	require.Errorf(t, err, "*testing.T can not be constructed automatically")
}

type (
	mockA struct{}
	mockB struct{}
)

func mockAToB(mockA) (o mockB) { return }
func mockBToA(mockB) (o mockA) { return }

func Test_ItCanDetectDependencyCycles(t *testing.T) {
	g, err := NewGraph()
	require.NoError(t, err)

	require.NoError(t, g.addConstructor(mockAToB))
	require.Error(t, g.addConstructor(mockBToA))
}

func Test_ItCanAddNewItemsToTheGraphOnFunctionExecution(t *testing.T) {
	g, err := NewGraph()
	require.NoError(t, err)

	// If the interior function returns an error, then the whole thing should
	// be aborted.
	expectedErr := fmt.Errorf("This is my error")
	require.ErrorIs(
		t,
		expectedErr,
		g.callErrorFunc(
			func() (int, float64, error) {
				return 0, 0, expectedErr
			},
		),
	)

	// No error means the graph should have values
	require.NoError(
		t,
		g.callErrorFunc(
			func() (int, float64, error) {
				return 1, 2, nil
			},
		),
	)

	require.NoError(
		t,
		g.callErrorFunc(
			func(i int, f float64) {
				require.Equal(t, 1, i)
				require.Equal(t, 2.0, f)
			},
		),
	)

}
