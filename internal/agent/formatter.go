package agent

import (
	"fmt"

	"git.sr.ht/~laruibasar/stock-agent/internal/valuation"
	"git.sr.ht/~laruibasar/stock-agent/pkg/models"
)

func BuildLLMContext(data *models.FinancialData, report *valuation.AnalysisResult, margin float64) string {
	return fmt.Sprintf(`
		Analyze the share based on the real data (TTM):

		### 1. Market data and id
		- Ticker: %s
		- Price: %.2f
		- Outstanding shares: %.0f
		- Market cap: %.2f

		### 2. Valuation report (Intrisic value):
		- **DCF (Base scenario)**: %.2f per share
		- **DCF (Conservative scenario)**: %.2f per share
		- **DCF (Optimistic scenario)**: %.2f per share
		- **Classic Graham formula**: %.2f per share
		- **Revised Growth formula**: %.2f per share
		- **Dividend Discount Model**: %.2f per share (valid: %t)

		### 3. Financial Health & Efficiency:
		- ROIC: %.2f%%
		- Interest (EBIT / Interest): %.2fx
		- Net Debt / EBITDA: %.2fx
		- FCF Conversion (FCF / Net income): %.2f
		- Health Check: %t

		### 4. TTM Data (last 12 months)
		- Free Cash Flow TTM: %.2f
		- EPS TTM: %.2f
		- Book Value Per Share (BVPS): %.2f
		- Net Debt: %.2f

		### User condition:
		- Margin of Safety: %.0f%%

		Please, generate the final report for the fundamental analysis with:
		1. Summary and Verdict: (Buy / Hold / Avoid).
		2. Analysis of margin of safety (current price vs DCF/Graham).
		3. Analysis of Financial health and Capital Allocation.
		4. Long-term risks.
		`,
		data.Ticker,
		data.Price,
		data.SharesOutstanding,
		data.Price*data.SharesOutstanding,
		report.Base.ShareValue,
		report.Conservative.ShareValue,
		report.Optimistic.ShareValue,
		report.Graham.Value,
		report.Graham.GrowthValue,
		report.DDM.Value,
		report.DDM.Valid,
		report.Health.ROIC*100,
		report.Health.InterestCoverage,
		report.Health.NetDebtToEBITDA,
		report.Health.FCFConversion,
		report.Health.IsHealthy,
		data.FreeCashFlow,
		data.EPS,
		data.BVPS,
		data.NetDebt,
		margin*100,
	)
}
