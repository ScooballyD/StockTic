package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"time"
)

var watchlistSymbols = []string{
	"AAPL", "MSFT", "NVDA", "AMD", "INTC",
	"AMZN", "TSLA", "WMT", "KO", "JPM",
	"BAC", "V", "XOM", "F", "DIS",
	"SPY", "QQQ", "VOO", "SCHD", "IWM",
}

// Compare at display precision. A missing provider field is not a zero.
func compare(n json.Number, calculated *big.Rat) string {
	if _, err := n.Float64(); err != nil {
		return "unavailable"
	}
	reported, ok := new(big.Rat).SetString(n.String())
	if !ok {
		return "unavailable"
	}
	if reported.FloatString(2) != calculated.FloatString(2) {
		return "mismatch"
	}
	return "match"
}

// This checks arithmetic only. Agreement cannot establish that the previous
// close belongs to the correct trading session or accounts for a split.
func inspect(q Quote, received time.Time) (string, bool) {
	observed := time.Unix(q.Timestamp, 0)
	if q.Timestamp <= 0 || observed.After(received) {
		return "check timestamp or local clock", false
	}
	// Age includes quiet periods and market closures, not just delivery lag.
	age := received.Sub(observed).Truncate(time.Second)
	delta, pct, ok := changes(q.Current, q.PreviousClose)
	if !ok {
		return fmt.Sprintf("age=%s change=unavailable", age), false
	}
	d, dp := compare(q.Change, delta), compare(q.Percent, pct)
	return fmt.Sprintf("age=%s change=%s (%s%%) d=%s dp=%s",
		age, delta.FloatString(2), pct.FloatString(2),
		d, dp), d == "match" && dp == "match"
}

// The caller must first establish that the two prices are comparable.
func changes(current, baseline json.Number) (*big.Rat, *big.Rat, bool) {
	if !positive(current) || !positive(baseline) {
		return nil, nil, false
	}
	price, okPrice := new(big.Rat).SetString(current.String())
	closePrice, okClose := new(big.Rat).SetString(baseline.String())
	if !okPrice || !okClose {
		return nil, nil, false
	}
	delta := new(big.Rat).Sub(price, closePrice)
	pct := new(big.Rat).Quo(delta, closePrice)
	return delta, pct.Mul(pct, big.NewRat(100, 1)), true
}

func checkWatchlist(out io.Writer, fetch func(string) (Quote, error), pause func(time.Duration)) bool {
	fmt.Fprintln(out, "Finnhub REST | session and adjustment basis unverified | age is time since quote")
	received, matched := 0, 0
	for i, symbol := range watchlistSymbols {
		if i > 0 {
			pause(time.Second)
		}
		q, err := fetch(symbol)
		if err != nil {
			fmt.Fprintf(out, "%s: %v\n", symbol, err)
			// Don't repeat a rejected credential or spend more quota after a limit.
			if err == quoteStatus(http.StatusUnauthorized) || err == quoteStatus(http.StatusForbidden) || err == quoteStatus(http.StatusTooManyRequests) {
				break
			}
			continue
		}
		received++
		result, agrees := inspect(q, time.Now())
		if agrees {
			matched++
		}
		fmt.Fprintf(out, "%-5s %s\n", symbol, result)
	}
	fmt.Fprintf(out, "Quotes received: %d/%d\n", received, len(watchlistSymbols))
	fmt.Fprintf(out, "Both changes agree to two decimals: %d/%d received\n", matched, received)
	return received == len(watchlistSymbols)
}
