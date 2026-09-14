package valuation

import (
	"math"
	"testing"
)

func TestCalculateGraham(t *testing.T) {
	tests := []struct {
		name           string
		eps            float64
		bvps           float64
		expectedResult GrahamOutput
	}{
		{
			name: "Calculate Graham for AAPL",
			eps:  7.43,
			bvps: 7.36,
			expectedResult: GrahamOutput{
				Value:       35,
				GrowthValue: 163,
			},
		},
		{
			name: "Calculate Graham for GOOGL",
			eps:  10.81,
			bvps: 52.37,
			expectedResult: GrahamOutput{
				Value:       113,
				GrowthValue: 238,
			},
		},
		{
			name: "Calculate Graham for RR",
			eps:  0.69,
			bvps: 0.34,
			expectedResult: GrahamOutput{
				Value:       2,
				GrowthValue: 15,
			},
		},
		{
			name: "Calculate Graham for KO",
			eps:  3.04,
			bvps: 8.40,
			expectedResult: GrahamOutput{
				Value:       24,
				GrowthValue: 67,
			},
		},
		{
			name: "Calculate Graham for TTE",
			eps:  5.78,
			bvps: 49.78,
			expectedResult: GrahamOutput{
				Value:       80,
				GrowthValue: 127,
			},
		},

		{
			name: "Calculate Graham zero book value",
			eps:  1,
			bvps: 0,
			expectedResult: GrahamOutput{
				Value:       0,
				GrowthValue: 22,
			},
		},
		{
			name: "Calculate Graham with negative values",
			eps:  -1,
			bvps: -1,
			expectedResult: GrahamOutput{
				Value:       0,
				GrowthValue: 0,
			},
		},
	}

	opts := GrahamOpts{
		GrowthRate: 7,
		Yield:      4.5,
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			in := GrahamInput{
				EPS:  test.eps,
				BVPS: test.bvps,
			}

			result := CalculateGraham(in, opts)

			if math.Round(result.Value) != test.expectedResult.Value ||
				math.Round(result.GrowthValue) != test.expectedResult.GrowthValue {
				t.Fatalf("test %s failed with value: %.2f and revised growth: %.2f", test.name, result.Value, result.GrowthValue)
			}
		})
	}
}
