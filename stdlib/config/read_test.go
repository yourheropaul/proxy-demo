package config

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yourheropaul/proxy-demo/stdlib/testutil"
)

type mockConfig01 struct {
	A string `yaml:"A"`
	B int    `yaml:"B"`
}

var mockConfigValues01 = &mockConfig01{
	A: "A",
	B: 42,
}

func Test_ItCaReadAndLoadAConfigFile(t *testing.T) {
	f := testutil.NewFileFinder(t, "fixtures")

	cfg, err := Read[mockConfig01](f.YAML("01"))
	require.Nil(t, err)
	require.Equal(t, mockConfigValues01, cfg)
}

func Test_ItCaReadnLoadAnFSConfigFile(t *testing.T) {
	cfg, err := ReadFS[mockConfig01](Fixtures, "fixtures/01.yaml")
	require.Nil(t, err)
	require.Equal(t, mockConfigValues01, cfg)
}
