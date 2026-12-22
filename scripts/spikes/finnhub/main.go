package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"time"
)

func main() {
	watchlist := flag.Bool("watchlist", false, "check 20 Finnhub symbols once")
	stream := flag.Bool("stream", false, "observe Finnhub trades for AAPL or the watchlist")
	duration := flag.Duration("duration", time.Minute, "stream observation period, e.g. 90s")
	flag.Parse()
	if *duration <= 0 || flag.NArg() > 0 {
		flag.Usage()
		os.Exit(2)
	}

	// Read API key from environment variable
	key := strings.TrimSpace(os.Getenv("FINNHUB_API_KEY"))

	// Stop execution if credential missing
	if key == "" {
		fmt.Fprintln(os.Stderr, "FINNHUB_API_KEY environment variable is missing")
		os.Exit(1)
	}

	if *stream {
		symbols := []string{"AAPL"}
		if *watchlist {
			symbols = watchlistSymbols
		}
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
		ctx, cancel := context.WithTimeout(ctx, *duration)
		fmt.Printf("Finnhub WebSocket experiment | %d symbols | %s | Ctrl+C to stop\n", len(symbols), *duration)
		err := runStream(ctx, os.Stdout, symbols, time.Second, func(ctx context.Context, stats *streamStats) error {
			return streamSession(ctx, os.Stdout, "wss://ws.finnhub.io", key, symbols, stats)
		})
		cancel()
		stop()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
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
