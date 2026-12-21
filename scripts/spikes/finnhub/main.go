package main

import (
	"fmt"
	"os"
	"strings"
	"time"
)

func main() {
	// Read API key from environment variable
	key := strings.TrimSpace(os.Getenv("FINNHUB_API_KEY"))

	// Stop execution if credential missing
	if key == "" {
		fmt.Fprintln(os.Stderr, "FINNHUB_API_KEY environment variable is missing")
		os.Exit(1)
	}

	// Request a quote for our first test symbol.
	const symbol = "AAPL"

	q, err := fetchQuote(key, symbol)

	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	// Display the returned market information.
	fmt.Println("Symbol:", symbol)
	fmt.Println("Current price:", q.Current)

	if positive(q.PreviousClose) {
		fmt.Println("Previous close:", q.PreviousClose)
	} else {
		fmt.Println("Previous close: unavailable")
	}

	fmt.Println("Quote time:", time.Unix(q.Timestamp, 0).UTC())
}
