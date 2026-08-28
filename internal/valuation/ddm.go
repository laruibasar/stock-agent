package valuation

type DDMInput struct {
	Dividend float64
}

type DDMOpts struct {
	Growth float64 // Dividend growth rate (g).
	Return float64 // Return rate required by investidor (r).
}

type DDMOutput struct {
	NextDividend float64
	Value        float64
	Valid        bool
}

// CalculateDDM calculates the Gordon Dividends Discount model,
// usefull for dividend payment companies.
func CalculateDDM(input DDMInput, opts DDMOpts) DDMOutput {
	if input.Dividend <= 0 || opts.Return <= opts.Growth {
		return DDMOutput{
			NextDividend: 0.0,
			Value:        0.0,
			Valid:        false,
		}
	}

	nextDividend := input.Dividend * (1 + opts.Growth)
	value := nextDividend / (opts.Return - opts.Growth)

	return DDMOutput{
		NextDividend: nextDividend,
		Value:        value,
		Valid:        true,
	}
}
