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

	analysis := valuation.RunAnalysis(data)

	return &analysis, nil
}
