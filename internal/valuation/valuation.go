// Package valuation includes all calculation methods to support a financial analysis of a company.
package valuation

import "git.sr.ht/~laruibasar/stock-agent/pkg/models"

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

	// Tax Rate default value, later to use a more standard tax.
	taxRate = 0.21
)

type AnalysisResult struct {
	Base         DCFOutput
	Conservative DCFOutput
	Optimistic   DCFOutput
	Graham       GrahamOutput
	DDM          DDMOutput
	Health       FinancialMetrics
}

func RunAnalysis(
	data *models.FinancialData,
) *AnalysisResult {
	// Safety check.
	if data == nil {
		return nil
	}

	// DCF calculation with three scenarions:
	// - base
	// - conservative
	// - optimistic
	dcfInput := DCFInput{
		FreeCashFlow: data.FreeCashFlow,
		Shares:       data.SharesOutstanding,
		NetDebt:      data.NetDebt,
	}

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

	// Graham calculation.
	grahamInput := GrahamInput{
		EPS:  data.EPS,
		BVPS: data.BVPS,
	}

	grahamOpts := GrahamOpts{
		GrowthRate: grahamGrowthRate,
		Yield:      grahamYield,
	}
	graham := CalculateGraham(grahamInput, grahamOpts)

	// DDM calculation for dividends.
	ddmInput := DDMInput{
		Dividend: data.Dividend,
	}

	ddmOpts := DDMOpts{
		Growth: ddmGrowthValue,
		Return: ddmReturnRate,
	}
	ddm := CalculateDDM(ddmInput, ddmOpts)

	// Financial health check.
	financialInput := FinancialInput{
		Capital:         data.InvestedCapital,
		Cash:            data.Cash,
		Debt:            data.TotalDebt,
		EBIT:            data.EBIT,
		EBITDA:          data.EBITDA,
		FCF:             data.FreeCashFlow,
		InterestExpense: data.InterestExpense,
		NetIncome:       data.NetIncome,
		TaxRate:         taxRate,
	}
	financial := CheckFinancial(financialInput)

	return &AnalysisResult{
		Base:         base,
		Conservative: conservative,
		Optimistic:   optimistic,
		Graham:       graham,
		DDM:          ddm,
		Health:       financial,
	}
}
