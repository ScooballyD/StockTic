package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"slices"
	"strings"
	"time"
)

func selectSymbols(stream, watchlist, spy, reverse, compareREST bool) ([]string, error) {
	if (spy && (!stream || watchlist)) || ((reverse || compareREST) && (!stream || !watchlist)) {
		return nil, fmt.Errorf("-spy requires -stream alone; -reverse and -compare require -stream -watchlist")
	}
	if spy {
		return []string{"SPY"}, nil
	}
	if !watchlist {
		return []string{"AAPL"}, nil
	}
	symbols := slices.Clone(watchlistSymbols)
	if reverse {
		slices.Reverse(symbols)
	}
	return symbols, nil
}

func main() {
	poll := flag.Bool("poll", false, "poll all 20 REST quotes once per minute for 15 minutes (use alone)")
	watchlist := flag.Bool("watchlist", false, "check 20 Finnhub symbols once")
	stream := flag.Bool("stream", false, "observe Finnhub trades for AAPL, SPY or the watchlist")
	spy := flag.Bool("spy", false, "stream SPY alone")
	reverse := flag.Bool("reverse", false, "reverse watchlist subscription order")
	compareREST := flag.Bool("compare", false, "compare ETF REST timestamps with watchlist stream activity")
	duration := flag.Duration("duration", time.Minute, "stream observation period, e.g. 90s")
	flag.Parse()
	if *poll && flag.NFlag() != 1 {
		fmt.Fprintln(os.Stderr, "use -poll alone (fixed 15-minute watchlist experiment)")
		os.Exit(2)
	}
	symbols, err := selectSymbols(*stream, *watchlist, *spy, *reverse, *compareREST)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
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

	if *poll {
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
		err := runPoll(ctx, os.Stdout, func(ctx context.Context, symbol string) (Quote, error) {
			return fetchQuoteContext(ctx, quoteEndpoint, key, symbol)
		})
		stop()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	if *stream {
		var comparison *quoteComparison
		if *compareREST {
			comparison = &quoteComparison{endpoint: quoteEndpoint}
		}
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
		ctx, cancel := context.WithTimeout(ctx, *duration)
		fmt.Printf("Finnhub WebSocket experiment | %d symbols | %s | Ctrl+C to stop\n", len(symbols), *duration)
		fmt.Println("Subscription order:", symbols)
		err := runStream(ctx, os.Stdout, symbols, time.Second, func(ctx context.Context, stats *streamStats) error {
			return streamSession(ctx, os.Stdout, "wss://ws.finnhub.io", key, symbols, stats, comparison)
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
