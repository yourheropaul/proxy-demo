package test

import (
	"testing"
)

func Test_ItCanParse(t *testing.T) {
	s := `
Some preamble text

Example: This name is optional
	When A something
	Then B something

example: 
	when C something
	then D something

Here's some more text

example: Three
	when E something
	then F something
`

	// FIXME: test
	ParseStoryFile(s)
}
