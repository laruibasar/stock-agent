package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"

	decimal "github.com/alpacahq/alpacadecimal"

	"git.sr.ht/~laruibasar/stock-agent/internal/agent"
	llmgemini "git.sr.ht/~laruibasar/stock-agent/internal/agent/llm-gemini"
	"git.sr.ht/~laruibasar/stock-agent/internal/fetcher/fmp"
)

func main() {
	ticker := flag.String("ticker", "", "The ticker for the share to perform the analysis.")
	margin := flag.Float64("margin", 0.20, "Margin of Safety for the analysis.")
	agentAI := flag.String("agent", "gemini", "The ai agent to use. Default Gemini.")
	flag.Parse()

	if *ticker == "" {
		log.Fatal("Ticker is required")
	}

	ctx := context.Background()

	fmpApikey := os.Getenv("FMP_API_KEY")
	if fmpApikey == "" {
		log.Fatalln("Failed to load FMP_API_KEY from environment")
	}

	if *agentAI != "gemini" {
		log.Fatalf("Agent \"%s\" not suported\n", *agentAI)
	}

	fmpFetcher := fmp.NewFetcher(fmpApikey)

	llmGeminiAPIKey := os.Getenv("LLM_API_KEY")
	if llmGeminiAPIKey == "" {
		log.Fatalln("Failed to load LLM_API_KEY from environment")
	}

	llmGeminiModel := os.Getenv("LLM_MODEL_")
	if llmGeminiModel == "" {
		llmGeminiModel = "gemini-3.5-flash-lite"
	}

	llmGeminiConfig := llmgemini.Config{
		Apikey: llmGeminiAPIKey,
		Model:  llmGeminiModel,
	}

	geminiClient, err := llmgemini.NewClient(ctx, llmGeminiConfig)
	if err != nil {
		log.Fatalf("error: %v", err)
	}

	agent := agent.NewAgent(fmpFetcher, geminiClient)

	marginRate := decimal.NewFromFloat(*margin)

	output, err := agent.RunAnalysis(ctx, *ticker, marginRate)
	if err != nil {
		log.Fatalf("failed to run agent for %s: %s", *ticker, err.Error())
	}

	fmt.Println(output)
}
