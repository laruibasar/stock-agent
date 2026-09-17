package valuation

import (
	"math"
	"testing"
)

func TestCheckFinancial(t *testing.T) {
	tests := []struct {
		name           string
		input          FinancialInput
		expectedResult FinancialMetrics
	}{
		{
			name: "Calculate financial metrics for AAPL",
			input: FinancialInput{
				Capital:         118923,
				Cash:            54697,
				Debt:            45190,
				EBIT:            133050,
				EBITDA:          144748,
				FCF:             98809,
				InterestExpense: -321,
				NetIncome:       112010,
				TaxRate:         0.159,
			},
			expectedResult: FinancialMetrics{
				FCFConversion:    1,
				InterestCoverage: 999,
				NetDebtToEBITDA:  0,
				ROIC:             1,
				IsHealthy:        true,
			},
		},
		{
			name: "Calculate financial metrics for GOOGL",
			input: FinancialInput{
				Capital:         339464,
				Cash:            126843,
				Debt:            -75800,
				EBIT:            129039,
				EBITDA:          147175,
				FCF:             40723,
				InterestExpense: 1667,
				NetIncome:       132170,
				TaxRate:         0.168,
			},
			expectedResult: FinancialMetrics{
				FCFConversion:    0,
				InterestCoverage: 77,
				NetDebtToEBITDA:  -1,
				ROIC:             0,
				IsHealthy:        false,
			},
		},
		{
			name: "Calculate financial metrics for RR",
			input: FinancialInput{
				Capital:         967,
				Cash:            6034,
				Debt:            -1759,
				EBIT:            5277,
				EBITDA:          5773,
				FCF:             4851,
				InterestExpense: -130,
				NetIncome:       5841,
				TaxRate:         0.158,
			},
			expectedResult: FinancialMetrics{
				FCFConversion:    1,
				InterestCoverage: 999,
				NetDebtToEBITDA:  -1,
				ROIC:             5,
				IsHealthy:        true,
			},
		},
		{
			name: "Calculate financial metrics for KO",
			input: FinancialInput{
				Capital:         63406,
				Cash:            15806,
				Debt:            31237,
				EBIT:            14394,
				EBITDA:          15444,
				FCF:             10995,
				InterestExpense: -79,
				NetIncome:       13107,
				TaxRate:         0.179,
			},
			expectedResult: FinancialMetrics{
				FCFConversion:    1,
				InterestCoverage: 999,
				NetDebtToEBITDA:  1,
				ROIC:             0,
				IsHealthy:        true,
			},
		},
		{
			name: "Calculate financial metrics for TTE",
			input: FinancialInput{
				Capital:         152851,
				Cash:            29725,
				Debt:            37968,
				EBIT:            21407,
				EBITDA:          35254,
				FCF:             -3596,
				InterestExpense: -273,
				NetIncome:       13127,
				TaxRate:         0.405,
			},
			expectedResult: FinancialMetrics{
				FCFConversion:    0,
				InterestCoverage: 999,
				NetDebtToEBITDA:  0,
				ROIC:             0,
				IsHealthy:        false,
			},
		},
		{
			name: "Calculate financial metrics for zero capital",
			input: FinancialInput{
				Capital:         0,
				Cash:            29725,
				Debt:            37968,
				EBIT:            21407,
				EBITDA:          35254,
				FCF:             -3596,
				InterestExpense: -273,
				NetIncome:       13127,
				TaxRate:         0.405,
			},
			expectedResult: FinancialMetrics{
				FCFConversion:    0,
				InterestCoverage: 999,
				NetDebtToEBITDA:  0,
				ROIC:             0,
				IsHealthy:        false,
			},
		},
		{
			name: "Calculate financial metrics for zero or negative EBITDA",
			input: FinancialInput{
				Capital:         152851,
				Cash:            29725,
				Debt:            37968,
				EBIT:            21407,
				EBITDA:          0,
				FCF:             -3596,
				InterestExpense: -273,
				NetIncome:       13127,
				TaxRate:         0.405,
			},
			expectedResult: FinancialMetrics{
				FCFConversion:    0,
				InterestCoverage: 999,
				NetDebtToEBITDA:  0,
				ROIC:             0,
				IsHealthy:        false,
			},
		},
		{
			name: "Calculate financial metrics for zero net income",
			input: FinancialInput{
				Capital:         152851,
				Cash:            29725,
				Debt:            37968,
				EBIT:            21407,
				EBITDA:          35254,
				FCF:             -3596,
				InterestExpense: -273,
				NetIncome:       0,
				TaxRate:         0.405,
			},
			expectedResult: FinancialMetrics{
				FCFConversion:    0,
				InterestCoverage: 999,
				NetDebtToEBITDA:  0,
				ROIC:             0,
				IsHealthy:        false,
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			result := CheckFinancial(test.input)

			if math.Round(result.FCFConversion) != test.expectedResult.FCFConversion {
				t.Fatalf("test %s failed FCF conversion with %.2f (%f), expected :%f", test.name, result.FCFConversion, math.Round(result.FCFConversion), test.expectedResult.FCFConversion)
			}

			if math.Round(result.InterestCoverage) != test.expectedResult.InterestCoverage {
				t.Fatalf("test %s failed interest with %.2f (%f), expected :%f", test.name, result.InterestCoverage, math.Round(result.InterestCoverage), test.expectedResult.InterestCoverage)
			}

			if math.Round(result.NetDebtToEBITDA) != test.expectedResult.NetDebtToEBITDA {
				t.Fatalf("test %s failed net debt to ebitda with %.2f (%f), expected :%f", test.name, result.NetDebtToEBITDA, math.Round(result.NetDebtToEBITDA), test.expectedResult.NetDebtToEBITDA)
			}

			if math.Round(result.ROIC) != test.expectedResult.ROIC {
				t.Fatalf("test %s failed ROIC with %.2f (%f), expected :%f", test.name, result.ROIC, math.Round(result.ROIC), test.expectedResult.ROIC)
			}

			if result.IsHealthy != test.expectedResult.IsHealthy {
				t.Fatalf("test %s failed %+v", test.name, result)
			}
		})
	}
}
