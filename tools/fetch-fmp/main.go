package main

import (
	"context"
	"fmt"
	"os"

	"git.sr.ht/~laruibasar/stock-agent/internal/fetcher/fmp"
)

func main() {
	apikey := os.Getenv("FMP_API_KEY")
	if apikey == "" {
		fmt.Println("failed to load FMP_API_KEY env var")

		return
	}

	f := fmp.NewFetcher(apikey)
	if f == nil {
		fmt.Println("failed to create client")
		return
	}

	ctx := context.Background()
	data, err := f.FetchData(ctx, "AAPL")
	if err != nil {
		fmt.Printf("error fetching data: %v\n", err)
		return
	}

	fmt.Printf("%v", data)
}
