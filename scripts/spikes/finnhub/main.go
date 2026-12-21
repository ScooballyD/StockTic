package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"time"
)

func main() {
	watchlist := flag.Bool("watchlist", false, "check 20 Finnhub symbols once")
	flag.Parse()

	// Read API key from environment variable
	key := strings.TrimSpace(os.Getenv("FINNHUB_API_KEY"))

	// Stop execution if credential missing
	if key == "" {
		fmt.Fprintln(os.Stderr, "FINNHUB_API_KEY environment variable is missing")
		os.Exit(1)
	}

	if *watchlist {
		if !checkWatchlist(os.Stdout, func(symbol string) (Quote, error) {
			return fetchQuote(key, symbol)
		}, time.Sleep) {
			os.Exit(1)
		}
		return
	}

	// Preserve the single-symbol check for debugging.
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
	fmt.Println("Finnhub REST | session and adjustment basis unverified")
	result, _ := inspect(q, time.Now())
	fmt.Println(result)
}
