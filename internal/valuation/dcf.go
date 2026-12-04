package valuation

import (
	decimal "github.com/alpacahq/alpacadecimal"

	"git.sr.ht/~laruibasar/pomain"
)

type DCFInput struct {
	FreeCashFlow decimal.Decimal
	Shares       decimal.Decimal
	NetDebt      decimal.Decimal
}

type DCFOpts struct {
	DiscountRate       decimal.Decimal // Discount rate  / WACC (e.g. 0.10 to 10%).
	GrowthRate         decimal.Decimal // Growth rate to use every year (e.g. 0.08 to 8%).
	GrowthTerminalRate decimal.Decimal // Perpetual growth rate g (e.g. 0.025 to 2.5%).
}

type DCFOutput struct {
	GrowthRate decimal.Decimal
	ShareValue decimal.Decimal
}

// CalculateDCF share value for a estimate of 5 years.
func CalculateDCF(info DCFInput, opts DCFOpts) DCFOutput {
	// 1. Discount free cash flow for 5 years.
	value := pomain.DiscountCashFlowWithGrowth(info.FreeCashFlow, opts.GrowthRate, opts.GrowthRate, opts.DiscountRate, 5)

	return DCFOutput{
		GrowthRate: opts.GrowthRate,
		ShareValue: value,
	}
}
