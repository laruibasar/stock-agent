package valuation

import "math"

const (
	classicMultiple = 22.5
)

type GrahamInput struct {
	EPS  float64 // Earning per Share.
	BVPS float64 // Book Value per Share.
}

type GrahamOpts struct {
	GrowthRate float64 // Growth rate (e.g. 7 for 7%).
	Yield      float64 // Bond yield AAA (e.g. 4.5).
}

type GrahamOutput struct {
	Value       float64 // Original value for Graham formula.
	GrowthValue float64 // Revised value, ajusted to growth.
}

// CalculateGraham calculates the Graham value, return the classic value and
// a revised Value for growth companies.
func CalculateGraham(input GrahamInput, opts GrahamOpts) GrahamOutput {
	// Classic method, only make sense to positive values.
	classic := calculateClassic(input.EPS, input.BVPS)

	// Revised growth method, to use on growth companies.
	revised := calculateRevised(input.EPS, opts.GrowthRate, opts.Yield)

	return GrahamOutput{
		Value:       classic,
		GrowthValue: revised,
	}
}

// calculateClassic calculates the classic Graham value.
// It needs the Earnings/Share and the Book Value/Share, using the variable 15 * 1.5 ~ 22.5
func calculateClassic(eps, bvps float64) float64 {
	value := 0.0

	if eps > 0 && bvps > 0 {
		value = math.Sqrt(classicMultiple * eps * bvps)
	}

	return value
}

// calculateRevised calculates the revised Value for growth companies.
// It uses the Earning/Share and the Yield of best bond categorie, uses the 8.5 default value.
func calculateRevised(eps, g, yield float64) float64 {
	value := 0.0

	if eps > 0 && yield > 0 {
		value = (eps * (8.5 + 2*g) * 4.4) / yield
	}

	return value
}
