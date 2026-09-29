// Package agent performs the operations needed to present the stock analysis.
package agent

import (
	"context"
	"encoding/json"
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

func (a *Agenter) RunAnalysis(ctx context.Context, ticker string, margin float64) (string, error) {
	// Fetch data.
	data, err := a.fetch.FetchData(ctx, ticker)
	if err != nil {
		return "", fmt.Errorf("error fetching data for %s: %w", ticker, err)
	}

	// Calculations.
	analysis := valuation.RunAnalysis(data)

	pretty(analysis)

	// Prompt for LLM.
	userPrompt := BuildLLMContext(data, analysis, margin)

	fmt.Printf("%s", userPrompt)

	// Call LLM.

	return "", nil
}

func pretty(analysis *valuation.AnalysisResult) {
	pretty, err := json.MarshalIndent(&analysis, "", "\t")
	if err != nil {
		fmt.Println(err.Error())
		fmt.Printf("failed to parse analysis. Dump: %#v", analysis)

		return
	}

	fmt.Printf("%s\n", pretty)
}
