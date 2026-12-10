package auth

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit"
	"github.com/stretchr/testify/require"
)

func Test_ItCanGenerateAndVerifyASignedToken(t *testing.T) {
	privateKey, err := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	require.NoError(t, err)

	generator := NewSignedTokenGenerator(privateKey)
	require.NotNil(t, generator)

	t.Run("New signed tokens can be generated", func(t *testing.T) {
		token, err := generator.GenerateSignedAuthToken(time.Now().Add(time.Hour))
		require.NoError(t, err)

		require.NoError(t, generator.VerifySignedToken(token))
	})

	t.Run("New signed tokens can be generated with issuer", func(t *testing.T) {
		issuer := gofakeit.Word()
		token, err := generator.GenerateSignedAuthTokenWithIssuer(issuer, time.Now().Add(time.Hour))
		require.NoError(t, err)

		require.NoError(t, generator.VerifySignedToken(token))
		require.Equal(t, issuer, token.Issuer())
	})

	t.Run("Invalid tokens return errors", func(t *testing.T) {
		require.Equal(t, ErrInvalidAuthToken, generator.VerifySignedToken("invalid"))
	})

	t.Run("Verification failure returns an error", func(t *testing.T) {
		require.Equal(t, ErrInvalidAuthToken, generator.VerifySignedToken("this-looks-valid_issuer_99999999999999_invalid-hex"))
		require.Equal(t, ErrAuthTokenVerificationFailed, generator.VerifySignedToken("this-looks-valid_issuer_99999999999999_3066"))
	})

	t.Run("Expired tokens return an error", func(t *testing.T) {
		token, err := generator.GenerateSignedAuthToken(time.Now().Add(-1 * time.Hour))
		require.NoError(t, err)

		require.Equal(t, ErrAuthTokenExpired, generator.VerifySignedToken(token))
	})
}

func Test_ItCanCreateASignedTokenGeneratorWithAPEMString(t *testing.T) {
	privateKey, err := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	require.NoError(t, err)

	derKey, err := x509.MarshalECPrivateKey(privateKey)
	require.NoError(t, err)

	keyBlock := &pem.Block{
		Type:  "EC PRIVATE KEY",
		Bytes: derKey,
	}

	pem := pem.EncodeToMemory(keyBlock)

	generator, err := NewSignedTokenGeneratorWithPEMString(string(pem))
	require.NoError(t, err)
	require.NotNil(t, generator)

	token, err := generator.GenerateSignedAuthToken(time.Now().Add(time.Hour))
	require.NoError(t, err)
	require.NoError(t, generator.VerifySignedToken(token))
}
