package random

import (
	"fmt"
	"regexp"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_ItCanGenerateARandomUniqueShortCodeComposedOfDistinguisgableCharacters(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}

	sampleSize := 10000
	codesChan := make(chan string, sampleSize)
	doneChan := make(chan struct{})
	errChan := make(chan error)

	go func() {
		wg := sync.WaitGroup{}
		wg.Add(sampleSize)

		for i := 0; i < sampleSize; i++ {
			go func() {
				code, err := Shortcode(7)
				if err != nil {
					errChan <- err
				}
				codesChan <- code
				wg.Done()
			}()
		}

		wg.Wait()
		doneChan <- struct{}{}
	}()

	select {
	case err := <-errChan:
		t.Fatalf("received error: %s", err.Error())

	case <-doneChan:
		require.Len(t, codesChan, sampleSize)
		close(codesChan)
	}

	uniqueCodes := map[string]any{}

	for code := range codesChan {
		assertValidShortcode(t, 7, code)
		if _, exists := uniqueCodes[code]; exists {
			t.Errorf("code %s is duplicated\n", code)
		}

		uniqueCodes[code] = struct{}{}
	}
}

var validShortcodeRegexp = regexp.MustCompile(fmt.Sprintf(`^[%s]+$`, distinguishableCharacters))

func assertValidShortcode(t *testing.T, l int, code string) {
	require.Len(t, code, l)
	require.Regexp(t, validShortcodeRegexp, code)
}

func Benchmark_GenerateShortCode(b *testing.B) {
	for n := 0; n < b.N; n++ {
		//nolint:errcheck
		Shortcode(6)
	}
}
