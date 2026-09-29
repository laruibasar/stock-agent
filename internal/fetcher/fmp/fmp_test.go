package fmp

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"testing"

	"github.com/google/go-cmp/cmp"

	"git.sr.ht/~laruibasar/stock-agent/internal/fetcher"
)

type MockHTTPClient struct {
	DoFunc func(req *http.Request) (*http.Response, error)
}

func (m *MockHTTPClient) Do(req *http.Request) (*http.Response, error) {
	return m.DoFunc(req)
}

func TestFetchIncomeStatement(t *testing.T) {
	body, err := os.ReadFile("testdata/income.json")
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name             string
		body             []byte
		status           int
		expectedError    error
		expectedResponse []IncomeStatement
	}{
		{
			name:          "Income statement call with success response",
			body:          body,
			status:        http.StatusOK,
			expectedError: nil,
			expectedResponse: []IncomeStatement{
				{
					Date:            "2026-06-27",
					EBIT:            35695000000,
					EBITDA:          39015000000,
					EPS:             2.04,
					InterestExp:     0,
					NetIncome:       29789000000,
					OperatingIncome: 35695000000,
				},
				{
					Date:            "2026-03-28",
					EBIT:            35833000000,
					EBITDA:          39324000000,
					EPS:             2.02,
					InterestExp:     0,
					NetIncome:       29578000000,
					OperatingIncome: 35885000000,
				},
				{
					Date:            "2025-12-27",
					EBIT:            51002000000,
					EBITDA:          54216000000,
					EPS:             2.85,
					InterestExp:     0,
					NetIncome:       42097000000,
					OperatingIncome: 50852000000,
				},
				{
					Date:            "2025-09-27",
					EBIT:            32804000000,
					EBITDA:          35931000000,
					EPS:             1.85,
					InterestExp:     0,
					NetIncome:       27466000000,
					OperatingIncome: 32427000000,
				},
			},
		},
		{
			name:             "Income status call return status error",
			body:             []byte(`{"Premium Query Parameter":"Special endpoint - This is not available"}`),
			status:           402,
			expectedError:    errors.New("http status error: 402"),
			expectedResponse: []IncomeStatement{},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			var probe []IncomeStatement

			mockClient := &MockHTTPClient{
				DoFunc: func(req *http.Request) (*http.Response, error) {
					return &http.Response{
						StatusCode: test.status,
						Body:       io.NopCloser(bytes.NewReader(test.body)),
						Header:     make(http.Header),
					}, nil
				},
			}

			err := fetcher.Fetch(context.Background(), mockClient, "", http.MethodGet, &probe)
			if err != nil {

				if err.Error() != test.expectedError.Error() {
					t.Fatalf("test \"%s\" failed with error: %v", test.name, err)
				}

				return
			}

			if len(probe) != 4 {
				t.Fatalf("test \"%s\" failed with incorrect response length: %d", test.name, len(probe))
			}

			if diff := cmp.Diff(test.expectedResponse, probe); diff != "" {
				t.Fatalf("test \"%s\" failed with incorrect parsing: %s", test.name, diff)
			}
		})
	}
}

func TestFetchBalanceStatement(t *testing.T) {
	body, err := os.ReadFile("testdata/balance.json")
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name             string
		body             []byte
		status           int
		expectedError    error
		expectedResponse []BalanceStatement
	}{
		{
			name:          "Balance sheet statement call with success response",
			body:          body,
			status:        http.StatusOK,
			expectedError: nil,
			expectedResponse: []BalanceStatement{
				{
					Date:                    "2026-06-27",
					CashAndEquiv:            39544000000,
					TotalAssets:             383266000000,
					TotalDebt:               84307000000,
					TotalLiabilities:        275746000000,
					TotalStockholdersEquity: 107520000000,
				},
			},
		},
		{
			name:             "Balance sheet statement call with return status error",
			body:             []byte(`{"Premium Query Parameter":"Special endpoint - This is not available"}`),
			status:           402,
			expectedError:    errors.New("http status error: 402"),
			expectedResponse: []BalanceStatement{},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			var probe []BalanceStatement

			mockClient := &MockHTTPClient{
				DoFunc: func(req *http.Request) (*http.Response, error) {
					return &http.Response{
						StatusCode: test.status,
						Body:       io.NopCloser(bytes.NewReader(test.body)),
						Header:     make(http.Header),
					}, nil
				},
			}

			err := fetcher.Fetch(context.Background(), mockClient, "", http.MethodGet, &probe)
			if err != nil {

				if err.Error() != test.expectedError.Error() {
					t.Fatalf("test \"%s\" failed with error: %v", test.name, err)
				}

				return
			}

			if len(probe) != 1 {
				t.Fatalf("test \"%s\" failed with incorrect response length: %d", test.name, len(probe))
			}

			if diff := cmp.Diff(test.expectedResponse[0], probe[0]); diff != "" {
				t.Fatalf("test \"%s\" failed with incorrect parsing: %s", test.name, diff)
			}
		})
	}
}

func TestFetchCashFlowStatement(t *testing.T) {
	body, err := os.ReadFile("testdata/cash-flow.json")
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name             string
		body             []byte
		status           int
		expectedError    error
		expectedResponse []CashFlowStatement
	}{
		{
			name:          "Cash flow statement call with success response",
			body:          body,
			status:        http.StatusOK,
			expectedError: nil,
			expectedResponse: []CashFlowStatement{
				{
					Date:              "2026-06-27",
					CapitalExp:        -2455000000,
					FreeCashFlow:      31914000000,
					Dividend:          -4035000000,
					OperatingCashFlow: 34369000000,
				},
				{
					Date:              "2026-03-28",
					CapitalExp:        -1971000000,
					FreeCashFlow:      26731000000,
					Dividend:          -3822000000,
					OperatingCashFlow: 28702000000,
				},
				{
					Date:              "2025-12-27",
					CapitalExp:        -2373000000,
					FreeCashFlow:      51552000000,
					Dividend:          -3921000000,
					OperatingCashFlow: 53925000000,
				},
				{
					Date:              "2025-09-27",
					CapitalExp:        -3242000000,
					FreeCashFlow:      26486000000,
					Dividend:          -3862000000,
					OperatingCashFlow: 29728000000,
				},
			},
		},
		{
			name:             "Cash flow statement call return status error",
			body:             []byte(`{"Premium Query Parameter":"Special endpoint - This is not available"}`),
			status:           402,
			expectedError:    errors.New("http status error: 402"),
			expectedResponse: []CashFlowStatement{},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			var probe []CashFlowStatement

			mockClient := &MockHTTPClient{
				DoFunc: func(req *http.Request) (*http.Response, error) {
					return &http.Response{
						StatusCode: test.status,
						Body:       io.NopCloser(bytes.NewReader(test.body)),
						Header:     make(http.Header),
					}, nil
				},
			}

			err := fetcher.Fetch(context.Background(), mockClient, "", http.MethodGet, &probe)
			if err != nil {

				if err.Error() != test.expectedError.Error() {
					t.Fatalf("test \"%s\" failed with error: %v", test.name, err)
				}

				return
			}

			if len(probe) != 4 {
				t.Fatalf("test \"%s\" failed with incorrect response length: %d", test.name, len(probe))
			}

			if diff := cmp.Diff(test.expectedResponse, probe); diff != "" {
				t.Fatalf("test \"%s\" failed with incorrect parsing: %s", test.name, diff)
			}
		})
	}
}

func TestFetchProfile(t *testing.T) {
	body, err := os.ReadFile("testdata/profile.json")
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name             string
		body             []byte
		status           int
		expectedError    error
		expectedResponse []CompanyProfile
	}{
		{
			name:          "Company profile call with success response",
			body:          body,
			status:        http.StatusOK,
			expectedError: nil,
			expectedResponse: []CompanyProfile{
				{
					Ticker:       "AAPL",
					ISIN:         "US0378331005",
					MarketCap:    4990029201000,
					Price:        339.75,
					LastDividend: 1.06,
				},
			},
		},
		{
			name:             "Company profile call return status error",
			body:             []byte(`{"Premium Query Parameter":"Special endpoint - This is not available"}`),
			status:           402,
			expectedError:    errors.New("http status error: 402"),
			expectedResponse: []CompanyProfile{},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			var probe []CompanyProfile

			mockClient := &MockHTTPClient{
				DoFunc: func(req *http.Request) (*http.Response, error) {
					return &http.Response{
						StatusCode: test.status,
						Body:       io.NopCloser(bytes.NewReader(test.body)),
						Header:     make(http.Header),
					}, nil
				},
			}

			err := fetcher.Fetch(context.Background(), mockClient, "", http.MethodGet, &probe)
			if err != nil {

				if err.Error() != test.expectedError.Error() {
					t.Fatalf("test \"%s\" failed with error: %v", test.name, err)
				}

				return
			}

			if len(probe) != 1 {
				t.Fatalf("test \"%s\" failed with incorrect response length: %d", test.name, len(probe))
			}

			if diff := cmp.Diff(test.expectedResponse[0], probe[0]); diff != "" {
				t.Fatalf("test \"%s\" failed with incorrect parsing: %s", test.name, diff)
			}
		})
	}
}

func TestFletchSharesFloat(t *testing.T) {
	body, err := os.ReadFile("testdata/shares.json")
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name             string
		body             []byte
		status           int
		expectedError    error
		expectedResponse ShareFloat
	}{
		{
			name:          "Shares float call with success response",
			body:          body,
			status:        http.StatusOK,
			expectedError: nil,
			expectedResponse: ShareFloat{
				FloatShares:       14576491739,
				OutstandingShares: 14594180000,
			},
		},
		{
			name:             "Shares float call return status error",
			body:             []byte(`{"Premium Query Parameter":"Special endpoint - This is not available"}`),
			status:           402,
			expectedError:    errors.New("http status error: 402"),
			expectedResponse: ShareFloat{},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			var probe []ShareFloat

			mockClient := &MockHTTPClient{
				DoFunc: func(req *http.Request) (*http.Response, error) {
					return &http.Response{
						StatusCode: test.status,
						Body:       io.NopCloser(bytes.NewReader(test.body)),
						Header:     make(http.Header),
					}, nil
				},
			}

			err := fetcher.Fetch(context.Background(), mockClient, "", http.MethodGet, &probe)
			if err != nil {

				if err.Error() != test.expectedError.Error() {
					t.Fatalf("test \"%s\" failed with error: %v", test.name, err)
				}

				return
			}

			if len(probe) != 1 {
				t.Fatalf("test \"%s\" failed with incorrect response length: %d", test.name, len(probe))
			}

			if diff := cmp.Diff(test.expectedResponse, probe[0]); diff != "" {
				t.Fatalf("test \"%s\" failed with wrong values for float: %.0f and outstanding: %.0f", test.name, probe[0].FloatShares, probe[0].OutstandingShares)
			}
		})
	}
}
