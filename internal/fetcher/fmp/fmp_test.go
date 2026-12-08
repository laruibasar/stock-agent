package fmp

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"testing"

	decimal "github.com/alpacahq/alpacadecimal"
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
					EBIT:            decimal.NewFromInt(35695000000),
					EBITDA:          decimal.NewFromInt(39015000000),
					EPS:             decimal.NewFromFloat(2.04),
					InterestExp:     decimal.NewFromInt(0),
					NetIncome:       decimal.NewFromInt(29789000000),
					OperatingIncome: decimal.NewFromInt(35695000000),
				},
				{
					Date:            "2026-03-28",
					EBIT:            decimal.NewFromInt(35833000000),
					EBITDA:          decimal.NewFromInt(39324000000),
					EPS:             decimal.NewFromFloat(2.02),
					InterestExp:     decimal.NewFromInt(0),
					NetIncome:       decimal.NewFromInt(29578000000),
					OperatingIncome: decimal.NewFromInt(35885000000),
				},
				{
					Date:            "2025-12-27",
					EBIT:            decimal.NewFromInt(51002000000),
					EBITDA:          decimal.NewFromInt(54216000000),
					EPS:             decimal.NewFromFloat(2.85),
					InterestExp:     decimal.NewFromInt(0),
					NetIncome:       decimal.NewFromInt(42097000000),
					OperatingIncome: decimal.NewFromInt(50852000000),
				},
				{
					Date:            "2025-09-27",
					EBIT:            decimal.NewFromInt(32804000000),
					EBITDA:          decimal.NewFromInt(35931000000),
					EPS:             decimal.NewFromFloat(1.85),
					InterestExp:     decimal.NewFromInt(0),
					NetIncome:       decimal.NewFromInt(27466000000),
					OperatingIncome: decimal.NewFromInt(32427000000),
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
					CashAndEquiv:            decimal.NewFromInt(39544000000),
					TotalAssets:             decimal.NewFromInt(383266000000),
					TotalDebt:               decimal.NewFromInt(84307000000),
					TotalLiabilities:        decimal.NewFromInt(275746000000),
					TotalStockholdersEquity: decimal.NewFromInt(107520000000),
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
					CapitalExp:        decimal.NewFromInt(-2455000000),
					FreeCashFlow:      decimal.NewFromInt(31914000000),
					Dividend:          decimal.NewFromInt(-4035000000),
					OperatingCashFlow: decimal.NewFromInt(34369000000),
				},
				{
					Date:              "2026-03-28",
					CapitalExp:        decimal.NewFromInt(-1971000000),
					FreeCashFlow:      decimal.NewFromInt(26731000000),
					Dividend:          decimal.NewFromInt(-3822000000),
					OperatingCashFlow: decimal.NewFromInt(28702000000),
				},
				{
					Date:              "2025-12-27",
					CapitalExp:        decimal.NewFromInt(-2373000000),
					FreeCashFlow:      decimal.NewFromInt(51552000000),
					Dividend:          decimal.NewFromInt(-3921000000),
					OperatingCashFlow: decimal.NewFromInt(53925000000),
				},
				{
					Date:              "2025-09-27",
					CapitalExp:        decimal.NewFromInt(-3242000000),
					FreeCashFlow:      decimal.NewFromInt(26486000000),
					Dividend:          decimal.NewFromInt(-3862000000),
					OperatingCashFlow: decimal.NewFromInt(29728000000),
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
					MarketCap:    decimal.NewFromInt(4990029201000),
					Price:        decimal.NewFromFloat(339.75),
					LastDividend: decimal.NewFromFloat(1.06),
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
				FloatShares:       decimal.NewFromInt(14576491739),
				OutstandingShares: decimal.NewFromInt(14594180000),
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
				t.Fatalf("test \"%s\" failed with wrong values for float: %s and outstanding: %s", test.name, probe[0].FloatShares.StringFixed(0), probe[0].OutstandingShares.StringFixed(0))
			}
		})
	}
}
