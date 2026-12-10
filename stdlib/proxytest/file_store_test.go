package proxytest

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_ItCanLoadAFileStoreFromAnFS(t *testing.T) {
	store, err := NewFileStoreFS(FixturesFS, ".")
	require.NoError(t, err)
	require.NotNil(t, store)
}
