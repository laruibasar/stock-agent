package valuation

import (
	"math"
	"testing"
)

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
			name:        "positive free cash flow",
			fcf:         3300.0,
			growth:      0.08,
			discount:    0.09,
			expectFCF:   4849.0,
			expectPvFCF: 16051.0,
		},
		//		{
		//			name:     "negative free cash flow",
		//			fcf:      -1000.0,
		//			growth:   0.8,
		//			discount: 0.025,
		//		},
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

			if math.Round(resultFCF) != test.expectFCF && math.Round(resultPvFCF) != test.expectPvFCF {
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
			name:                    "terminal value with positive cash flow",
			fcf:                     4849.0,
			growthTerminal:          0.025,
			discount:                0.09,
			expectedTerminalValue:   76465.0,
			expectedPvTerminalValue: 49697.0,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			resultTerminalValue, resultPvTerminalValue := calculateTerminalValue(test.fcf, test.growthTerminal, test.discount)

			if math.Round(resultTerminalValue) != test.expectedTerminalValue &&
				math.Round(resultPvTerminalValue) != test.expectedPvTerminalValue {
				t.Fatalf("Test %s failed with terminal value: %f", test.name, resultTerminalValue)
			}
		})
	}
}
