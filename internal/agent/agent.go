// Package agent performs the operations needed to present the stock analysis.
package agent

import (
	"context"
	"fmt"

	"git.sr.ht/~laruibasar/stock-agent/internal/fetcher"
	"git.sr.ht/~laruibasar/stock-agent/internal/valuation"
)

type Agenter struct {
	fetch fetcher.Fetcher
}

func NewAgent(f fetcher.Fetcher) *Agenter {
	return &Agenter{
		fetch: f,
	}
}

func (a *Agenter) RunAnalysis(ctx context.Context, ticker string) (*valuation.AnalysisResult, error) {
	data, err := a.fetch.FetchData(ctx, ticker)
	if err != nil {
		return nil, fmt.Errorf("error fetching data for %s: %w", ticker, err)
	}

	dcfInput := valuation.DCFInput{
		FreeCashFlow: data.FreeCashFlow,
		Shares:       data.SharesOutstanding,
		NetDebt:      data.NetDebt,
	}

	grahamInput := valuation.GrahamInput{
		EPS:  data.EPS,
		BVPS: data.BVPS,
	}

	ddmInput := valuation.DDMInput{
		Dividend: data.Dividend,
	}

	financialInput := valuation.FinancialInput{
		Capital:         data.InvestedCapital,
		Cash:            data.Cash,
		Debt:            data.TotalDebt,
		EBIT:            data.EBIT,
		EBITDA:          data.EBITDA,
		FCF:             data.FreeCashFlow,
		InterestExpense: data.InterestExpense,
		NetIncome:       data.NetIncome,
		TaxRate:         0.21, // A default value for now.
	}

	analysis := valuation.RunAnalysis(
		dcfInput,
		grahamInput,
		ddmInput,
		financialInput,
	)

	return &analysis, nil
}
