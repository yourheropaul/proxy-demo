package random

import (
	"crypto/rand"
	"errors"
	"fmt"
)

var ErrWrongLength = errors.New("wrong length")

func String(length int, chars []byte) (string, error) {
	if length == 0 {
		return "", nil
	}

	clen := len(chars)
	if clen < 2 || clen > 256 {
		return "", ErrWrongLength
	}

	maxrb := 255 - (256 % clen)
	output := make([]byte, length)
	randomBytes := make([]byte, length)
	i := 0
	for {
		if _, err := rand.Read(randomBytes); err != nil {
			return "", fmt.Errorf("uniuri: error reading random bytes: %s", err.Error())
		}
		for _, rb := range randomBytes {
			c := int(rb)
			if c > maxrb {
				// Skip this number to avoid modulo bias.
				continue
			}
			output[i] = chars[c%clen]
			i++
			if i == length {
				return string(output), nil
			}
		}
	}
}
