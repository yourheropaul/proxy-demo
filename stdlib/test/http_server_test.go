package test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert/yaml"
	"github.com/stretchr/testify/require"
)

func Test_ItCanSetUpAnHttpServer(t *testing.T) {
	cfgString := `
name: "basic"

endpoints:
  - method: GET
    path: /users/123
    response:
      status: 200
      headers:
        Content-Type: application/json
      body: |
        {
          "id": 123,
          "name": "Alice"
        }
`
	var cfg HTTPServerConfig
	require.NoError(t, yaml.Unmarshal([]byte(cfgString), &cfg))

	server := NewHTTPServer(cfg)
	require.NotNil(t, server)

	res, err := http.Get(server.URL + "/users/123")
	require.NoError(t, err)

	require.Equal(t, 200, res.StatusCode)
}
