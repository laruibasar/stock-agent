package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"

	"git.sr.ht/~laruibasar/stock-agent/internal/agent"
	"git.sr.ht/~laruibasar/stock-agent/internal/fetcher/fmp"
)

func main() {
	ticker := flag.String("ticker", "", "The ticker for the stock to perform the analysis.")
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

	analysis, err := agent.RunAnalysis(ctx, *ticker)
	if err != nil {
		log.Fatalf("failed to run stock agent for %s: %s", *ticker, err.Error())
	}

	pretty, err := json.MarshalIndent(&analysis, "", "\t")
	if err != nil {
		fmt.Println(err.Error())
		fmt.Printf("failed to parse analysis. Dump: %#v", analysis)

		return
	}

	fmt.Printf("%s", pretty)
}
