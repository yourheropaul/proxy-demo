package testutil

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
)

type FileFinder struct {
	BaseDir string
}

func NewFileFinder(t *testing.T, relativePath string) *FileFinder {
	_, filename, _, ok := runtime.Caller(1)
	require.True(t, ok)

	return &FileFinder{
		BaseDir: filepath.Join(
			filepath.Dir(filename),
			relativePath,
		)}
}

func (f *FileFinder) YAML(public string) string {
	return filepath.Join(
		f.BaseDir,
		public+".yaml",
	)
}
