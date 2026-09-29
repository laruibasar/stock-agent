package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"

	"git.sr.ht/~laruibasar/stock-agent/internal/agent"
	"git.sr.ht/~laruibasar/stock-agent/internal/fetcher/fmp"
)

func main() {
	ticker := flag.String("ticker", "", "The ticker for the share to perform the analysis.")
	margin := flag.Float64("margin", 0.20, "Margin of Safety for the analysis.")
	flag.Parse()

	if *ticker == "" {
		log.Fatal("Ticker is required")
	}

	ctx := context.Background()

	fmpApikey := os.Getenv("FMP_API_KEY")
	if fmpApikey == "" {
		log.Fatalln("failed to load FMP_API_KEY from environment")
	}

	fmpFetcher := fmp.NewFetcher(fmpApikey)

	agent := agent.NewAgent(fmpFetcher)

	output, err := agent.RunAnalysis(ctx, *ticker, *margin)
	if err != nil {
		log.Fatalf("failed to run agent for %s: %s", *ticker, err.Error())
	}

	fmt.Println(output)
}
