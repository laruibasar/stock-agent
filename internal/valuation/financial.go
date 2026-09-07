package valuation

type FinancialInput struct {
	Capital         float64
	Cash            float64
	Debt            float64
	EBIT            float64
	EBITDA          float64
	FCF             float64
	InterestExpense float64
	NetIncome       float64
	TaxRate         float64
}

type FinancialMetrics struct {
	FCFConversion    float64
	InterestCoverage float64
	NetDebtToEBITDA  float64
	ROIC             float64
	IsHealthy        bool
}

func CheckFinancial(input FinancialInput) FinancialMetrics {
	var metrics FinancialMetrics

	if input.Capital > 0 {
		nopat := input.EBIT * (1 - input.TaxRate)

		metrics.ROIC = nopat / input.Capital
	}

	metrics.InterestCoverage = 999.0 // High value to simulate no interest.
	if input.InterestExpense > 0 {
		metrics.InterestCoverage = input.EBIT / input.InterestExpense
	}

	netDebt := input.Debt - input.Cash
	if input.EBITDA > 0 {
		metrics.NetDebtToEBITDA = netDebt / input.EBITDA
	}

	if input.NetIncome > 0 {
		metrics.FCFConversion = input.FCF / input.NetIncome
	}

	// Health chech.
	metrics.IsHealthy = metrics.ROIC > 0.10 &&
		metrics.InterestCoverage >= 4.0 &&
		metrics.NetDebtToEBITDA <= 3.0 &&
		metrics.FCFConversion >= 0.75

	return metrics
}
