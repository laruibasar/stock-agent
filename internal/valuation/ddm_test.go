package valuation

import (
	"math"
	"testing"

	"git.sr.ht/~laruibasar/stock-agent/pkg/utils"
)

func TestCalculateDDM(t *testing.T) {
	tests := []struct {
		name           string
		dividend       float64
		expectedResult DDMOutput
	}{
		{
			name:     "Calculate DDM for AAPL",
			dividend: 1.02,
			expectedResult: DDMOutput{
				NextDividend: 1.0608,
				Value:        18,
				Valid:        true,
			},
		},
		{
			name:     "Calculate DDM for GOOGL",
			dividend: 0.83,
			expectedResult: DDMOutput{
				NextDividend: 0.8632,
				Value:        14,
				Valid:        true,
			},
		},
		{
			name:     "Calculate DDM for RR",
			dividend: 0.10,
			expectedResult: DDMOutput{
				NextDividend: 0.104,
				Value:        2,
				Valid:        true,
			},
		},
		{
			name:     "Calculate DDM for KO",
			dividend: 2.06,
			expectedResult: DDMOutput{
				NextDividend: 2.1424,
				Value:        36,
				Valid:        true,
			},
		},
		{
			name:     "Calculate DDM for TTE",
			dividend: 3.99,
			expectedResult: DDMOutput{
				NextDividend: 4.1496,
				Value:        69,
				Valid:        true,
			},
		},

		{
			name:     "Calculate DDM zero dividend",
			dividend: 0,
			expectedResult: DDMOutput{
				NextDividend: 0,
				Value:        0,
				Valid:        false,
			},
		},
	}

	opts := DDMOpts{
		Growth: 0.04,
		Return: 0.1,
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			in := DDMInput{
				Dividend: test.dividend,
			}

			result := CalculateDDM(in, opts)

			if utils.IsEqualFloat64(result.NextDividend, test.expectedResult.NextDividend) != true ||
				math.Round(result.Value) != test.expectedResult.Value ||
				result.Valid != test.expectedResult.Valid {
				t.Fatalf("test %s failed with next dividend: %.5f (%.5f) and value: %f - [%t]", test.name, result.NextDividend, test.expectedResult.NextDividend, math.Round(result.Value), result.Valid)
			}
		})
	}
}
