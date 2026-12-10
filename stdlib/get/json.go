package get

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func JSON[T any](url string) (result T, _ error) {
	resp, err := http.Get(url)
	if err != nil {
		return result, fmt.Errorf("cannot fetch URL %q: %v", url, err)
	}
	// nolint
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return result, fmt.Errorf("unexpected http GET status: %s", resp.Status)
	}
	err = json.NewDecoder(resp.Body).Decode(&result)
	if err != nil {
		return result, fmt.Errorf("cannot decode JSON: %v", err)
	}
	return
}
