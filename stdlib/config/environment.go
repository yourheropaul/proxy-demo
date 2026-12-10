package config

import (
	"errors"
	"os"
)

var ErrUnknownEnvironment = errors.New("unknown environment")

const (
	OSEnvEnvironment = "ENVIRONMENT"
)

//go:generate go run github.com/dmarkham/enumer -type=Environment -json -text -yaml -sql -transform=kebab
type Environment int

const (
	Local Environment = iota
	Develop
	Prod
)

func Path(env Environment, configPaths map[Environment]string) (string, error) {
	path, exists := configPaths[env]
	if !exists {
		return "", ErrUnknownEnvironment
	}

	return path, nil
}

func CurrentEnvironment() (Environment, error) {
	osEnv := os.Getenv("ENVIRONMENT")
	if osEnv == "" {
		return Prod, nil
	}

	return EnvironmentString(osEnv)
}
