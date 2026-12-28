package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"time"
)

const pollRounds = 15

type pollStats struct {
	quoteProgress
	ages                            []int64
	lastAdvance                     time.Time
	longestGap                      time.Duration
	over3, over15, failures, missed int
}

// calculates quote freshness and tracks timestamp advancement for each symbol.
func (s *pollStats) observe(timestamp int64, received time.Time) {
	previous := s.latest
	s.record(timestamp, received.Unix())
	age := received.Unix() - timestamp
	if age < 0 {
		return
	}
	s.ages = append(s.ages, age)
	if age > 180 {
		s.over3++
	}
	if age > 900 {
		s.over15++
	}
	// Include the final stretch without an advance through the last usable sample.
	if !s.lastAdvance.IsZero() {
		s.longestGap = max(s.longestGap, received.Sub(s.lastAdvance))
	}
	if s.latest > previous {
		s.lastAdvance = received
	}
}

// converts collected statistics into a readable summary without exposing market prices.
func (s *pollStats) report(out io.Writer, symbol string) {
	ages, gap := "-", "-"
	if n := len(s.ages); n > 0 {
		slices.Sort(s.ages)
		ages = fmt.Sprintf("%d/%d", s.ages[(n-1)/2], s.ages[n-1])
		if n > 1 {
			gap = s.longestGap.Round(time.Second).String()
		}
	}
	fmt.Fprintf(out, "%-6s %2d %3d %12s %8s %4d %5d %6d %4d %4d\n",
		symbol, s.samples, s.advances, ages, gap, s.over3, s.over15, s.future, s.failures, s.missed)
}

// Anchor each request to its own time slot. Slow requests cannot cause a
// catch-up burst or push later rounds past the end of the experiment.
func runPoll(ctx context.Context, out io.Writer, fetch func(context.Context, string) (Quote, error)) error {
	start := time.Now()
	step := time.Minute / time.Duration(len(watchlistSymbols))
	stats := make([]pollStats, len(watchlistSymbols))
	requests, limits := 0, 0
	fmt.Fprintf(out, "Finnhub REST | start=%s | 15 minutes | 20 symbols | Ctrl+C for partial results\n", start.UTC().Format(time.RFC3339))
	defer func() {
		fmt.Fprintf(out, "Elapsed=%s requests=%d/%d HTTP429=%d\n", time.Since(start).Round(time.Millisecond), requests, pollRounds*len(stats), limits)
		fmt.Fprintln(out, "Symbol OK Adv   Age50/max(s)   MaxGap  >3m  >15m Future Fail Miss")
		for i, symbol := range watchlistSymbols {
			stats[i].report(out, symbol)
		}
	}()
	for slot := range pollRounds * len(stats) {
		due := start.Add(time.Duration(slot) * step)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Until(due)):
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		i := slot % len(stats)
		if i == 0 {
			fmt.Fprintf(out, "Pass %d/%d\n", slot/len(stats)+1, pollRounds)
		}
		end := due.Add(step)
		if !time.Now().Before(end) {
			stats[i].missed++
			continue
		}
		requestCtx, cancel := context.WithDeadline(ctx, end)
		requests++
		q, err := fetch(requestCtx, watchlistSymbols[i])
		received := time.Now()
		cancel()
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			stats[i].failures++
			switch err {
			case quoteStatus(http.StatusTooManyRequests):
				limits++
				return errors.New("REST polling stopped: HTTP 429 rate limit")
			case quoteStatus(http.StatusUnauthorized), quoteStatus(http.StatusForbidden):
				return errors.New("REST polling stopped: check credentials or permissions")
			}
			continue
		}
		stats[i].observe(q.Timestamp, received)
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(time.Until(start.Add(pollRounds * time.Minute))):
		return nil
	}
}
