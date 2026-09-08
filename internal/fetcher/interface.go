// Package fetcher handles all data fetching from online sources.
package fetcher

import (
	"context"
	"net/http"

	"git.sr.ht/~laruibasar/stock-agent/pkg/models"
)

// Fetcher is an interface to allow different implementations
// for the API to do the call for it.
// The implementation should handle each data so that it can interact
// with the package "valuation".
type Fetcher interface {
	FetchData(ctx context.Context, ticker string) (*models.FinancialData, error)
}

// HTTPClient is an wrapper for help in testing.
type HTTPClient interface {
	Do(req *http.Request) (*http.Response, error)
}
