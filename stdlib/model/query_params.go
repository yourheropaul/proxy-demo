package model

import (
	"github.com/google/go-querystring/query"
)

func QueryParams(input any) (string, error) {
	params, err := query.Values(input)
	if err != nil {
		return "", err
	}

	return params.Encode(), nil
}
