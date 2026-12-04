// Package agent performs the operations needed to present the stock analysis.
package agent

import (
	"context"
	"encoding/json"
	"fmt"

	decimal "github.com/alpacahq/alpacadecimal"

	"git.sr.ht/~laruibasar/stock-agent/internal/fetcher"
	"git.sr.ht/~laruibasar/stock-agent/internal/valuation"
)

type Agenter struct {
	fetch fetcher.Fetcher
	agent LLM
}

func NewAgent(f fetcher.Fetcher, a LLM) *Agenter {
	return &Agenter{
		fetch: f,
		agent: a,
	}
}

func (a *Agenter) RunAnalysis(ctx context.Context, ticker string, margin decimal.Decimal) (string, error) {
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
	request, err := a.agent.Run(ctx, userPrompt)
	if err != nil {
		return "", fmt.Errorf("analysis error: %w", err)
	}

	return request, nil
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
