package plaintext

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_ItCanProduceAnEmailWithSomeParagraphs(t *testing.T) {
	buf := bytes.Buffer{}

	entry := Email(
		Paragraph("hello"),
		Paragraphf("hello again %s", "user"),
		Line("last line"),
	)

	require.NoError(t, entry.Render(&buf))
}
