package auth

import (
	"fmt"
	"time"

	"github.com/yourheropaul/proxy-demo/stdlib/random"
)

var (
	authTokenCharacters = []byte("ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789")
)

func Token() (string, error) {
	rand, err := random.String(64, authTokenCharacters)
	if err != nil {
		return "", err
	}

	return "yhp" + fmt.Sprintf("%x-", time.Now().UnixNano()) + rand, nil
}

type TokenGenerator struct{}

func NewTokenGenerator() *TokenGenerator {
	return &TokenGenerator{}
}

func (g *TokenGenerator) GenerateAuthToken() (string, error) {
	return Token()
}
