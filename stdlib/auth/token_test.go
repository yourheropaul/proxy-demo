package auth

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_ItCanGenerateAUniqueSessionToken(t *testing.T) {
	_, err := Token()
	require.NoError(t, err)

	if testing.Short() {
		return
	}

	ids := map[string]struct{}{}
	for i := 0; i < 1000000; i++ {
		id, err := Token()
		require.NoError(t, err)
		if _, exists := ids[id]; exists {
			t.Errorf("Duplicate token")
		}
		ids[id] = struct{}{}
	}
}

func Benchmark_GenerateSessionToken(b *testing.B) {
	// run the Fib function b.N times
	for n := 0; n < b.N; n++ {
		//nolint
		Token()
	}
}
