package model

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

type mockInvalidatableModel struct{}

type mockValidatableModel struct {
	numberOfErrors int
}

func (m *mockValidatableModel) Validate() (output []error) {
	for i := 0; i < m.numberOfErrors; i++ {
		output = append(output, mockIndexedError(i))
	}

	return
}

func mockIndexedError(index int) error {
	return fmt.Errorf("this is error %d", index)
}

func Test_ItWontTryToValidateAModelThatCantBeValidated(t *testing.T) {
	require.Nil(t, Validate(&mockInvalidatableModel{}))
}

func Test_ItCanValidateAModelThatCanBeValidated(t *testing.T) {
	t.Run("No errors", func(t *testing.T) {
		input := &mockValidatableModel{numberOfErrors: 0}
		require.Nil(t, Validate(input))
	})

	t.Run("One error", func(t *testing.T) {
		input := &mockValidatableModel{numberOfErrors: 1}
		err := Validate(input)
		require.NotNil(t, err)
		require.Equal(t, mockIndexedError(0).Error(), err.Error())
	})

	t.Run("Two errors", func(t *testing.T) {
		input := &mockValidatableModel{numberOfErrors: 2}
		err := Validate(input)
		require.NotNil(t, err)
		errString := mockIndexedError(0).Error() + " [+1 more error(s)]"
		require.Equal(t, errString, err.Error())
	})
}
