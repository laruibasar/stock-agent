package valuation

import (
	"math"
	"testing"

	decimal "github.com/alpacahq/alpacadecimal"
)

func TestMainCalculateDCF(t *testing.T) {
	tests := []struct {
		name           string
		freeCashFlow   decimal.Decimal
		netDebt        decimal.Decimal
		shares         decimal.Decimal
		expectedResult DCFOutput
	}{
		{
			name:         "DCF for AAPL",
			freeCashFlow: decimal.NewFromInt(98767),
			netDebt:      decimal.NewFromInt(45182),
			shares:       decimal.NewFromInt(15590),
			expectedResult: DCFOutput{
				ShareValue: decimal.NewFromInt(123),
			},
		},
		{
			name:         "DCF for GOOGL",
			freeCashFlow: 73266,
			netDebt:      -75800,
			shares:       12230,
			expectedResult: DCFOutput{
				EnterpriseValue: 1459684,
				EquityValue:     1535484,
				ShareValue:      126,
			},
		},
		{
			name:         "DCF for RR",
			freeCashFlow: 3580,
			netDebt:      -1762,
			shares:       8320,
			expectedResult: DCFOutput{
				EnterpriseValue: 71325,
				EquityValue:     73087,
				ShareValue:      9,
			},
		},
		{
			name:         "DCF for KO",
			freeCashFlow: 5296,
			netDebt:      29686,
			shares:       4300,
			expectedResult: DCFOutput{
				EnterpriseValue: 105513,
				EquityValue:     75827,
				ShareValue:      18,
			},
		},
		{
			name:         "DCF for HSBA",
			freeCashFlow: 25105,
			netDebt:      0,
			shares:       17160,
			expectedResult: DCFOutput{
				EnterpriseValue: 500169,
				EquityValue:     500169,
				ShareValue:      29,
			},
		},
		{
			name:         "DCF for TTE",
			freeCashFlow: 10390,
			netDebt:      32587,
			shares:       2280,
			expectedResult: DCFOutput{
				EnterpriseValue: 207001,
				EquityValue:     174414,
				ShareValue:      76,
			},
		},
	}

	dcfOpts := DCFOpts{
		DiscountRate:       0.09,
		GrowthRate:         0.08,
		GrowthTerminalRate: 0.025,
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			dcf := DCFInput{
				FreeCashFlow: test.freeCashFlow,
				Shares:       test.shares,
				NetDebt:      test.netDebt,
			}

			result := CalculateDCF(dcf, dcfOpts)

			if math.Round(result.EnterpriseValue) != test.expectedResult.EnterpriseValue ||
				math.Round(result.EquityValue) != test.expectedResult.EquityValue ||
				math.Round(result.ShareValue) != test.expectedResult.ShareValue {

				t.Fatalf("Test %s failed with dcf output of enterprise: %.2f equity: %.2f eps:%.2f", test.name, result.EnterpriseValue, result.EquityValue, result.ShareValue)
			}
		})
	}
}

func TestCalculateDCF(t *testing.T) {
	tests := []struct {
		name        string
		fcf         float64
		growth      float64
		discount    float64
		expectFCF   float64
		expectPvFCF float64
	}{
		{
			name:        "cash flow for AAPL",
			fcf:         98767.0,
			growth:      0.08,
			discount:    0.09,
			expectFCF:   145121.0,
			expectPvFCF: 480408.0,
		},
		{
			name:        "cash flow for GOOGL",
			fcf:         73266.0,
			growth:      0.08,
			discount:    0.09,
			expectFCF:   107652.0,
			expectPvFCF: 356370.0,
		},
		{
			name:        "cash flow for RR",
			fcf:         3580.0,
			growth:      0.08,
			discount:    0.09,
			expectFCF:   5260.0,
			expectPvFCF: 17413.0,
		},
		{
			name:        "cash flow for KO",
			fcf:         5296.0,
			growth:      0.08,
			discount:    0.09,
			expectFCF:   7782.0,
			expectPvFCF: 25760.0,
		},
		{
			name:        "cash flow for HSBA",
			fcf:         25105.0,
			growth:      0.08,
			discount:    0.09,
			expectFCF:   36887.0,
			expectPvFCF: 122112.0,
		},
		{
			name:        "cash flow for TTE",
			fcf:         10390.0,
			growth:      0.08,
			discount:    0.09,
			expectFCF:   15266.0,
			expectPvFCF: 50538.0,
		},
		{
			name:     "zero free cash flow",
			fcf:      0.0,
			growth:   0.08,
			discount: 0.09,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			resultFCF, resultPvFCF := calculateDCF(test.fcf, test.growth, test.discount)

			if math.Round(resultPvFCF) != test.expectPvFCF ||
				math.Round(resultFCF) != test.expectFCF {
				t.Fatalf("Test %s failed with FCF5: %.2f pvFCF: %.2f", test.name, resultFCF, resultPvFCF)
			}
		})
	}
}

func TestCalculateTerminalValue(t *testing.T) {
	tests := []struct {
		name                    string
		fcf                     float64
		growthTerminal          float64
		discount                float64
		expectedTerminalValue   float64
		expectedPvTerminalValue float64
	}{
		{
			name:                    "terminal value cash flow for AAPL",
			fcf:                     145121.13,
			growthTerminal:          0.025,
			discount:                0.09,
			expectedTerminalValue:   2288449.0,
			expectedPvTerminalValue: 1487335.0,
		},
		{
			name:                    "terminal value cash flow for GOOGL",
			fcf:                     107651.79,
			growthTerminal:          0.025,
			discount:                0.09,
			expectedTerminalValue:   1697586.0,
			expectedPvTerminalValue: 1103314.0,
		},
		{
			name:                    "terminal value cash flow for RR",
			fcf:                     5260.19,
			growthTerminal:          0.025,
			discount:                0.09,
			expectedTerminalValue:   82949.0,
			expectedPvTerminalValue: 53911.0,
		},
		{
			name:                    "terminal value cash flow for KO",
			fcf:                     7781.56,
			growthTerminal:          0.025,
			discount:                0.09,
			expectedTerminalValue:   122709.0,
			expectedPvTerminalValue: 79753.0,
		},
		{
			name:                    "terminal value cash flow for HSBA",
			fcf:                     36887.48,
			growthTerminal:          0.025,
			discount:                0.09,
			expectedTerminalValue:   581687.0,
			expectedPvTerminalValue: 378057.0,
		},
		{
			name:                    "terminal value cash flow for TTE",
			fcf:                     15266.32,
			growthTerminal:          0.025,
			discount:                0.09,
			expectedTerminalValue:   240738.0,
			expectedPvTerminalValue: 156463.0,
		},
		{
			name:                    "zero free cash flow",
			fcf:                     0.0,
			growthTerminal:          0.025,
			discount:                0.09,
			expectedTerminalValue:   0.0,
			expectedPvTerminalValue: 0.0,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			resultTerminalValue, resultPvTerminalValue := calculateTerminalValue(test.fcf, test.growthTerminal, test.discount)

			if math.Round(resultTerminalValue) != test.expectedTerminalValue ||
				math.Round(resultPvTerminalValue) != test.expectedPvTerminalValue {
				t.Fatalf("Test %s failed with terminal value: %f", test.name, resultTerminalValue)
			}
		})
	}
}

func TestCalculateEnterpriseValue(t *testing.T) {
	tests := []struct {
		name                    string
		pvFCF                   float64
		pvTerminalValue         float64
		expectedEnterpriseValue float64
	}{
		{
			name:                    "Entreprise value for AAPL",
			pvFCF:                   480408.0,
			pvTerminalValue:         1487335.0,
			expectedEnterpriseValue: 1967743.0,
		},
		{
			name:                    "Entreprise value for GOOGL",
			pvFCF:                   356370.0,
			pvTerminalValue:         1103314.0,
			expectedEnterpriseValue: 1459684.0,
		},
		{
			name:                    "Entreprise value for RR",
			pvFCF:                   17413.0,
			pvTerminalValue:         53911.0,
			expectedEnterpriseValue: 71324.0,
		},
		{
			name:                    "Entreprise value for KO",
			pvFCF:                   25760.0,
			pvTerminalValue:         79753.0,
			expectedEnterpriseValue: 105513.0,
		},
		{
			name:                    "Entreprise value for HSBA",
			pvFCF:                   122112.0,
			pvTerminalValue:         378057.0,
			expectedEnterpriseValue: 500169.0,
		},
		{
			name:                    "Entreprise value for TTE",
			pvFCF:                   50538.0,
			pvTerminalValue:         156463.0,
			expectedEnterpriseValue: 207001.0,
		},
		{
			name:                    "Entreprise value for zero cash flow",
			pvFCF:                   0.0,
			pvTerminalValue:         0.0,
			expectedEnterpriseValue: 0.0,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			enterpriseValue := calculateEnterpriseValue(test.pvFCF, test.pvTerminalValue)

			if math.Round(enterpriseValue) != test.expectedEnterpriseValue {
				t.Fatalf("test failed with enterprise value %.2f\n", enterpriseValue)
			}
		})
	}
}

func TestCalculateEquityValue(t *testing.T) {
	tests := []struct {
		name            string
		enterpriseValue float64
		netDebt         float64
		expectedEquity  float64
	}{
		{
			name:            "equity value for AAPL",
			enterpriseValue: 1967743.0,
			netDebt:         45182.0,
			expectedEquity:  1922561.0,
		},
		{
			name:            "equity value for GOOGL",
			enterpriseValue: 1459684.0,
			netDebt:         -75800.0,
			expectedEquity:  1535484,
		},
		{
			name:            "equity value for RR",
			enterpriseValue: 71324.0,
			netDebt:         -1762,
			expectedEquity:  73086,
		},
		{
			name:            "equity value for KO",
			enterpriseValue: 105513.0,
			netDebt:         29686,
			expectedEquity:  75827,
		},
		{
			name:            "equity value for HSBA",
			enterpriseValue: 500169.0,
			netDebt:         0,
			expectedEquity:  500169.0,
		},
		{
			name:            "equity value for TTE",
			enterpriseValue: 207001.0,
			netDebt:         32587,
			expectedEquity:  174414,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			equity := calculateEquityValue(test.enterpriseValue, test.netDebt)

			if math.Round(equity) != test.expectedEquity {
				t.Fatalf("Test %s failed with equity value: %.2f", test.name, equity)
			}
		})
	}
}

func TestCalculateEquityPerShare(t *testing.T) {
	tests := []struct {
		name        string
		equity      float64
		shares      float64
		expectedEPS float64
	}{
		{
			name:        "equity value for AAPL",
			equity:      1922561.0,
			shares:      15590.0,
			expectedEPS: 123,
		},
		{
			name:        "equity value for GOOGL",
			equity:      1535484.0,
			shares:      12230.0,
			expectedEPS: 126,
		},
		{
			name:        "equity value for RR",
			equity:      73086,
			shares:      8320.0,
			expectedEPS: 9,
		},
		{
			name:        "equity value for KO",
			equity:      75827,
			shares:      4300,
			expectedEPS: 18,
		},
		{
			name:        "equity value for HSBA",
			equity:      500169.0,
			shares:      17160,
			expectedEPS: 29,
		},
		{
			name:        "equity value for TTE",
			equity:      174414,
			shares:      2280,
			expectedEPS: 76,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			eps := calculateEquityPerShare(test.equity, test.shares)

			if math.Round(eps) != test.expectedEPS {
				t.Fatalf("Test %s failed with eps: %.2f", test.name, eps)
			}
		})
	}
}
