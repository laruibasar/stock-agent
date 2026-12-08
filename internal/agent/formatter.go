package agent

import (
	"fmt"

	decimal "github.com/alpacahq/alpacadecimal"

	"git.sr.ht/~laruibasar/stock-agent/internal/valuation"
	"git.sr.ht/~laruibasar/stock-agent/pkg/models"
)

func BuildLLMContext(data *models.FinancialData, report *valuation.AnalysisResult, margin decimal.Decimal) string {
	marginValue := margin.Mul(decimal.NewFromInt(100)).StringFixed(0)

	return fmt.Sprintf(`
		Analyze the share based on the real data (TTM):

		### 1. Market data and id
		- Ticker: %s
		- Price: %s
		- Outstanding shares: %s
		- Market cap: %s

		### 2. Valuation report (Intrisic value):
		- **DCF (Base scenario)**: %s per share
		- **DCF (Conservative scenario)**: %s per share
		- **DCF (Optimistic scenario)**: %s per share
		- **Classic Graham formula**: %s per share
		- **Revised Growth formula**: %s per share
		- **Dividend Discount Model**: %s per share (valid: %t)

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
		- Margin of Safety: %s%%

		Please, generate the final report for the fundamental analysis with:
		1. Summary and Verdict: (Buy / Hold / Avoid).
		2. Analysis of margin of safety (current price vs DCF/Graham).
		3. Analysis of Financial health and Capital Allocation.
		4. Long-term risks.
		`,
		data.Ticker,
		data.Price.StringFixedBank(2),
		data.SharesOutstanding.StringFixed(0),
		data.Price.Mul(data.SharesOutstanding).StringFixed(3),
		report.Base.ShareValue.StringFixedBank(2),
		report.Conservative.ShareValue.StringFixedBank(2),
		report.Optimistic.ShareValue.StringFixedBank(2),
		report.Graham.Value.StringFixedBank(2),
		report.Graham.GrowthValue.StringFixed(2),
		report.DDM.Value.StringFixedBank(2),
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
		marginValue,
	)
}
