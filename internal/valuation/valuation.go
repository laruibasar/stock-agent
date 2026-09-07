// Package valuation includes all calculation methods to support a financial analysis of a company.
package valuation

const (
	discountRate = 0.10
	terminalRate = 0.025

	// Growth for dcf.
	baseGrowth         = 0.08
	conservativeGrowth = 0.05
	optimisticGrowth   = 0.10

	// Graham values.
	grahamGrowthRate = 7.0
	grahamYield      = 4.5

	// DDM values.
	ddmGrowthValue = 0.05 // Represent a 5% dividend growth.
	ddmReturnRate  = 0.07 // Represent a 7% return.
)

type AnalysisResult struct {
	Base         DCFOutput
	Conservative DCFOutput
	Optimistic   DCFOutput
	Graham       GrahamOutput
	DDM          DDMOutput
	Health       FinancialMetrics
}

func AnalysisValue(
	dcfInput DCFInput,
	grahamInput GrahamInput,
	ddmInput DDMInput,
	financialInput FinancialInput,
) AnalysisResult {
	// DCF calculation with three scenarions:
	// - base
	// - conservative
	// - optimistic

	baseOpts := DCFOpts{
		DiscountRate:       discountRate,
		GrowthRate:         baseGrowth,
		GrowthTerminalRate: terminalRate,
	}
	base := CalculateDCF(dcfInput, baseOpts)

	conservativeOpts := DCFOpts{
		DiscountRate:       discountRate,
		GrowthRate:         conservativeGrowth,
		GrowthTerminalRate: terminalRate,
	}
	conservative := CalculateDCF(dcfInput, conservativeOpts)

	optimisticOpts := DCFOpts{
		DiscountRate:       discountRate,
		GrowthRate:         optimisticGrowth,
		GrowthTerminalRate: terminalRate,
	}
	optimistic := CalculateDCF(dcfInput, optimisticOpts)

	grahamOpts := GrahamOpts{
		GrowthRate: grahamGrowthRate,
		Yield:      grahamYield,
	}
	graham := CalculateGraham(grahamInput, grahamOpts)

	ddmOpts := DDMOpts{
		Growth: ddmGrowthValue,
		Return: ddmReturnRate,
	}
	ddm := CalculateDDM(ddmInput, ddmOpts)

	financial := CheckFinancial(financialInput)

	return AnalysisResult{
		Base:         base,
		Conservative: conservative,
		Optimistic:   optimistic,
		Graham:       graham,
		DDM:          ddm,
		Health:       financial,
	}
}
