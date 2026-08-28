// Package valuation includes all calculation methods to support calculate the Intrisic Valuations for companies.
package valuation

import (
	"math"
)

type DCFInput struct {
	FreeCashFlow float64
	Shares       float64
	NetDebt      float64
}

type DCFOpts struct {
	DiscountRate       float64 // Discount rate  / WACC (e.g. 0.10 to 10%).
	GrowthRate         float64 // Growth rate to use every year (e.g. 0.08 to 8%).
	GrowthTerminalRate float64 // Perpetual growth rate g (e.g. 0.025 to 2.5%).
}

type DCFOutput struct {
	GrowthRate      float64
	EntrepriseValue float64
	EquityValue     float64
	ShareValue      float64
}

func CalculateDCF(info DCFInput, opts DCFOpts) DCFOutput {
	// 1. Discount free cash flow for 5 years.
	fcf, pvFCF := calculateDCF(info.FreeCashFlow, opts.GrowthRate, opts.DiscountRate)

	// 2. Gordon's terminal value model.
	_, pvTerminalValue := calculateTerminalValue(fcf, opts.GrowthTerminalRate, opts.DiscountRate)

	// 3. Entreprise valuation and equity.
	entrepriseValue := calculateEnterpriseValue(pvFCF, pvTerminalValue)

	equityValue := calculateEquityValue(entrepriseValue, info.NetDebt)

	shareValue := calculateEquityPerShare(equityValue, info.Shares)

	return DCFOutput{
		GrowthRate:      opts.GrowthRate,
		EntrepriseValue: entrepriseValue,
		EquityValue:     equityValue,
		ShareValue:      shareValue,
	}
}

// calculateDCF calculate the sum of the free cash flow for 5 years.
// It requires the growth rate (g) and the discount rate (r).
func calculateDCF(initialFCF, g, r float64) (fcf float64, pvFCF float64) {
	fcf = initialFCF

	for t := 1; t <= 5; t++ {
		// Calculate the free cash flow for next year and update.
		fcf *= (1 + g)

		// Calculate the present value for the cash flow.
		pvFCF += fcf / math.Pow(1+r, float64(t))
	}

	return
}

// calculateTerminalValue calculate the Gordon's terminal value and present value.
// It requires the free cash flow of the 5th year, the terminal growth rate (gt)
// and the discount rate (r).
func calculateTerminalValue(fcf, gt, r float64) (terminalValue, pvTerminalValue float64) {
	terminalValue = (fcf * (1 + gt)) / (r - gt)

	pvTerminalValue = terminalValue / math.Pow(1+r, float64(5))

	return
}

// calculateEnterpriseValue calculates the enterprise value based on the present value from DCF and terminal value.
// It needed the discounted cash flow and the terminal value based on Gordon model.
func calculateEnterpriseValue(pvFCF, pvTerminalValue float64) float64 {
	return pvFCF + pvTerminalValue
}

// calculateEquityValue calculates the equity value for the company.
func calculateEquityValue(enterpriseValue, netDebt float64) float64 {
	return enterpriseValue - netDebt
}

// calculateEquityPerShare calculates the value per share of the equity company.
// It uses the equity value for the company and the outstanding shares.
func calculateEquityPerShare(equity, shares float64) float64 {
	return equity / shares
}
