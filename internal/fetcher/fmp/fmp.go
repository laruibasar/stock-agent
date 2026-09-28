// Package fmp contains data related to the model available in Financial Modeling Prep API.
package fmp

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	"git.sr.ht/~laruibasar/stock-agent/internal/fetcher"
	"git.sr.ht/~laruibasar/stock-agent/pkg/models"
)

const calls = 5

// fmpFetcher implements the call to Financial Modeling Prep API.
// This is one of the financial data provider that can be used.
// To fetch all required data, we need calls to:
// - income-statement
// - balance-sheet
// - cash flow
// - profile
type fpmFetcher struct {
	apiKey     string
	baseURL    string
	httpClient fetcher.HTTPClient
}

func NewFetcher(apiKey string) *fpmFetcher {
	return &fpmFetcher{
		apiKey:  apiKey,
		baseURL: "https://financialmodelingprep.com/stable",
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (f *fpmFetcher) FetchData(ctx context.Context, ticker string) (*models.FinancialData, error) {
	var (
		wg sync.WaitGroup

		incomeStmts  []IncomeStatement
		balanceStmts []BalanceStatement
		cashFlows    []CashFlowStatement
		profile      []CompanyProfile
		shares       []ShareFloat

		errIncome, errBalance, errCash, errProfile, errShares error
	)

	wg.Add(calls)

	// 1. Fetch Income Statements (for last 4 quarters).
	go func() {
		defer wg.Done()
		url := fmt.Sprintf("%s/income-statement?symbol=%s&limit=4&period=quarter&apikey=%s", f.baseURL, ticker, f.apiKey)
		errIncome = fetcher.Fetch(ctx, f.httpClient, url, http.MethodGet, &incomeStmts)
	}()

	// 2. Fetch Balance Sheets (Last reported quarter).
	go func() {
		defer wg.Done()
		url := fmt.Sprintf("%s/balance-sheet-statement?symbol=%s&limit=1&period=quarter&apikey=%s", f.baseURL, ticker, f.apiKey)
		errBalance = fetcher.Fetch(ctx, f.httpClient, url, http.MethodGet, &balanceStmts)
	}()

	// 3. Fetch Cash Flow Statements (for the last 4 quarters).
	go func() {
		defer wg.Done()
		url := fmt.Sprintf("%s/cash-flow-statement?symbol=%s&limit=4&period=quarter&apikey=%s", f.baseURL, ticker, f.apiKey)
		errCash = fetcher.Fetch(ctx, f.httpClient, url, http.MethodGet, &cashFlows)
	}()

	// 4. Fetch company info.
	go func() {
		defer wg.Done()
		url := fmt.Sprintf("%s/profile?symbol=%s&apikey=%s", f.baseURL, ticker, f.apiKey)
		errProfile = fetcher.Fetch(ctx, f.httpClient, url, http.MethodGet, &profile)
	}()

	// 5. Fetch shares info.
	go func() {
		defer wg.Done()
		url := fmt.Sprintf("%s/shares-float?symbol=%s&apikey=%s", f.baseURL, ticker, f.apiKey)
		errShares = fetcher.Fetch(ctx, f.httpClient, url, http.MethodGet, &shares)
	}()

	wg.Wait()

	if err := fetcher.HasError(errIncome, errBalance, errCash, errProfile, errShares); err != nil {
		return nil, fmt.Errorf("fail to fetch data for %s: %w", ticker, err)
	}

	if len(incomeStmts) < 4 &&
		len(balanceStmts) == 0 &&
		len(cashFlows) < 4 &&
		len(profile) == 0 &&
		len(shares) == 0 {
		return nil, fmt.Errorf("fetch data error for %s", ticker)
	}

	return Map(incomeStmts, balanceStmts, cashFlows, profile, shares), nil
}
