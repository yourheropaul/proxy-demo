package proxy

import (
	"time"

	"github.com/yourheropaul/proxy-demo/stdlib/auth"
)

type (
	TokenGeneratorConfig struct {
		StringIdentifier `yaml:",inline"`
		PrivateKey       string        `yaml:"private_key"`
		TTL              time.Duration `yaml:"ttl"`
	}

	TokenGenerator struct {
		*auth.SignedTokenGenerator
		config TokenGeneratorConfig
	}
)

var NewTokenGeneratorManager = CreateManager(NewTokenGenerator)

func NewTokenGenerator(cfg TokenGeneratorConfig) (*TokenGenerator, error) {
	tg, err := auth.NewSignedTokenGeneratorWithPEMString(cfg.PrivateKey)
	if err != nil {
		return nil, err
	}

	return &TokenGenerator{
		SignedTokenGenerator: tg,
		config:               cfg,
	}, nil
}

func (t *TokenGenerator) GenerateToken() (auth.SignedToken, error) {
	return t.GenerateSignedAuthTokenWithIssuer(
		t.config.ID(),
		time.Now().Add(t.config.TTL),
	)
}
