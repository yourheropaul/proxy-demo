package auth

import (
	"context"
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

type SignedToken string

func (s SignedToken) Valid() bool {
	parts := strings.Split(string(s), "_")
	return len(parts) == 4
}

func (s SignedToken) SignedString() string {
	return string(s)
}

func (s SignedToken) Token() string {
	return strings.Split(string(s), "_")[0]
}

func (s SignedToken) Issuer() string {
	return strings.Split(string(s), "_")[1]
}

func (s SignedToken) Expiry() string {
	return strings.Split(string(s), "_")[2]
}

func (s SignedToken) ExpiryTime() (time.Time, error) {
	i, err := strconv.ParseInt(s.Expiry(), 10, 64)
	if err != nil {
		return time.Time{}, err
	}
	return time.Unix(i, 0), nil
}

func (s SignedToken) TokenIssuerAndExpiry() string {
	return strings.Join(
		[]string{
			s.Token(),
			s.Issuer(),
			s.Expiry(),
		},
		"_",
	)
}

func (s SignedToken) Signature() string {
	return strings.Split(string(s), "_")[3]
}

type SignedTokenGeneratorConfig struct {
	PrivateKey string `yaml:"private_key" env:"PRIVATE_KEY" env-description:"PEM-formatted EC private key"`
}

type SignedTokenGenerator struct {
	privateKey *ecdsa.PrivateKey
}

func NewSignedTokenGenerator(privateKey *ecdsa.PrivateKey) *SignedTokenGenerator {
	return &SignedTokenGenerator{
		privateKey: privateKey,
	}
}

func NewSignedTokenGeneratorWithPEMString(pemStr string) (*SignedTokenGenerator, error) {
	block, _ := pem.Decode([]byte(pemStr))
	if block == nil {
		return nil, errors.New("failed to parse PEM block containing the key")
	}

	key, err := x509.ParseECPrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse EC private key: %w", err)
	}

	return NewSignedTokenGenerator(key), nil
}

func NewSignedTokenGeneratorWithConfig(config SignedTokenGeneratorConfig) (*SignedTokenGenerator, error) {
	return NewSignedTokenGeneratorWithPEMString(config.PrivateKey)
}

func (s *SignedTokenGenerator) GenerateSignedAuthTokenWithIssuer(issuer string, expiry time.Time) (SignedToken, error) {
	rawToken, err := Token()
	if err != nil {
		return "", err
	}

	rawToken += fmt.Sprintf("_%s", issuer)
	rawToken += fmt.Sprintf("_%d", expiry.Unix())

	hash := sha256.Sum256([]byte(rawToken))
	sig, err := ecdsa.SignASN1(rand.Reader, s.privateKey, hash[:])
	if err != nil {
		return "", err
	}

	rawToken += fmt.Sprintf("_%x", sig)

	return SignedToken(rawToken), nil
}

func (s *SignedTokenGenerator) GenerateSignedAuthToken(expiry time.Time) (SignedToken, error) {
	return s.GenerateSignedAuthTokenWithIssuer("", expiry)
}

func (s *SignedTokenGenerator) VerifySignedToken(signedToken SignedToken) error {
	if !signedToken.Valid() {
		return ErrInvalidAuthToken
	}

	hash := sha256.Sum256([]byte(signedToken.TokenIssuerAndExpiry()))

	expiry, err := strconv.ParseInt(signedToken.Expiry(), 10, 64)
	if err != nil {
		return ErrInvalidAuthToken
	}

	sig, err := hex.DecodeString(signedToken.Signature())
	if err != nil {
		return ErrInvalidAuthToken
	}

	if !ecdsa.VerifyASN1(&s.privateKey.PublicKey, hash[:], sig) {
		return ErrAuthTokenVerificationFailed
	}

	expiryTime := time.Unix(expiry, 0)
	if expiryTime.Before(time.Now()) {
		return ErrAuthTokenExpired
	}

	return nil
}

func (s *SignedTokenGenerator) UnsignedTokenFromContext(ctx context.Context) (string, error) {
	value, exists := ctx.Value(authContextKey{}).(string)
	if !exists {
		return "", ErrNoAuthToken
	}

	token := SignedToken(value)

	if err := s.VerifySignedToken(token); err != nil {
		return token.Token(), err
	}

	return token.Token(), nil
}
