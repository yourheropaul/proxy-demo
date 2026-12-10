package test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_ItCanGetArgumentsOutOfSteps(t *testing.T) {
	shm := StepHandlerMap{}

	shm.Add(
		"step a",
		func() {},
	)

	shm.Add(
		"step b (.+)",
		func() {},
	)

	t.Run("basic sanity test", func(t *testing.T) {
		_, args, err := shm.Handlers(NewStep("", "step a"))
		require.NoError(t, err)
		require.Equal(t, StepArguments{}, args)
	})

	t.Run("basic sanity test", func(t *testing.T) {
		_, args, err := shm.Handlers(NewStep("", "step b argument"))
		require.NoError(t, err)
		require.Equal(t, StepArguments{"argument"}, args)
	})
}
