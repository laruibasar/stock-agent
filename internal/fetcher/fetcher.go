package fetcher

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// Fetch handles the http call and json parser from the response.
func Fetch(ctx context.Context, client HTTPClient, url string, method string, target any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}

	resp, err := client.Do(req)
	if err != nil {
		return err
	}

	//nolint:errcheck // No need to check the body close call.
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("http status error: %d", resp.StatusCode)
	}

	return json.NewDecoder(resp.Body).Decode(target)
}

// HasError checks if any error in the arguments has an error to report back.
func HasError(errs ...error) error {
	for _, err := range errs {
		if err != nil {
			return err
		}
	}

	return nil
}
