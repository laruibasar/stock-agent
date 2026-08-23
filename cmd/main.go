package main

import (
	"flag"
	"log"
)

func main() {
	ticker := flag.String("ticker", "", "The ticker for the stock to perform the analysis. By default will search GOOG (Alphabet Class A stock).")
	margin := flag.Float64("margin", 0.30, "The safety margin to consider when performing the analysis on the stock intrisic value.")
	flag.Parse()

	if *ticker == "" {
		log.Fatal("Ticker is required")
	}

	log.Default().Printf("Run stock agent to calculate the intrisic value for stock: %v, with safety margin: %.2f\n", *ticker, *margin)
}
