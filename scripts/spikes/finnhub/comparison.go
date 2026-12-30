package main

import (
	"context"
	"fmt"
	"io"
	"time"
)

var comparisonSymbols = []string{"SPY", "VOO", "SCHD", "QQQ"}

type quoteComparison struct {
	endpoint string
	failed   bool
}

type quoteProgress struct {
	latest                    int64
	samples, advances, future int
}

// The first usable REST timestamp establishes a baseline, not an update.
func (p *quoteProgress) record(timestamp, received int64) {
	if timestamp > received {
		p.future++
		return
	}
	p.samples++
	if timestamp > p.latest {
		if p.latest != 0 {
			p.advances++
		}
		p.latest = timestamp
	}
}

// Wait five seconds between requests, rotating through the four ETFs.
// Only the polling goroutine writes the REST counters.
func (c *quoteComparison) poll(ctx context.Context, key string, progress []quoteProgress, interval time.Duration) string {
	for i := 0; ctx.Err() == nil; i = (i + 1) % len(comparisonSymbols) {
		q, err := fetchQuoteContext(ctx, c.endpoint, key, comparisonSymbols[i])
		if ctx.Err() != nil {
			break
		}
		if err != nil {
			c.failed = true
			if status, ok := err.(quoteStatus); ok {
				return status.Error()
			}
			return "quote request or validation failed"
		}
		progress[i].record(q.Timestamp, time.Now().Unix())
		select {
		case <-ctx.Done():
			return ""
		case <-time.After(interval):
		}
	}
	return ""
}

// Start after subscription writes. Finish before reconnecting so gaps cannot
// count as REST updates during an active WebSocket session.
func (c *quoteComparison) start(ctx context.Context, key string, stats *streamStats, out io.Writer) func() {
	ctx, stop := context.WithCancel(ctx)
	before := make([]int, len(comparisonSymbols))
	for i, symbol := range comparisonSymbols {
		before[i] = stats.newerBySymbol[symbol]
	}
	progress := make([]quoteProgress, len(comparisonSymbols))
	done := make(chan string, 1)
	go func() { done <- c.poll(ctx, key, progress, 5*time.Second) }()
	return func() {
		stop()
		if reason := <-done; reason != "" {
			fmt.Fprintln(out, "REST comparison incomplete. Polling stopped:", reason)
		}
		fmt.Fprintln(out, "ETF comparison for this connection (at least two REST samples needed):")
		for i, symbol := range comparisonSymbols {
			p := progress[i]
			fmt.Fprintf(out, "%s | REST samples=%d advances=%d future=%d | WS newer=%d\n",
				symbol, p.samples, p.advances, p.future, stats.newerBySymbol[symbol]-before[i])
		}
	}
}
