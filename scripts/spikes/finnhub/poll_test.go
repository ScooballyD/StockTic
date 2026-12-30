package main

import (
	"context"
	"errors"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

func TestPollSchedule(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		var out strings.Builder
		calls := 0
		err := runPoll(t.Context(), &out, func(ctx context.Context, symbol string) (Quote, error) {
			if symbol != watchlistSymbols[calls%20] || time.Since(start) != time.Duration(calls)*3*time.Second {
				t.Fatalf("unexpected request %d for %s at %v", calls, symbol, time.Since(start))
			}
			calls++
			time.Sleep(200 * time.Millisecond)
			return Quote{Timestamp: time.Now().Unix() - 30}, nil
		})
		if err != nil || calls != 300 || time.Since(start) != 15*time.Minute {
			t.Fatal(err, calls, time.Since(start))
		}
		for _, symbol := range watchlistSymbols {
			if !strings.Contains(strings.Join(strings.Fields(out.String()), " "), symbol+" 15 14 30/30 1m0s 0 0 0 0 0") {
				t.Fatal(out.String())
			}
		}
	})
}

func TestPollFreshness(t *testing.T) {
	var s pollStats
	start := time.Unix(1700000000, 0)
	for i, age := range []int64{180, 240, 900, 901, -1, 0, 60} {
		at := start.Add(time.Duration(i) * time.Minute)
		s.observe(at.Unix()-age, at)
	}
	var out strings.Builder
	s.report(&out, "DEMO")
	if got := strings.Join(strings.Fields(out.String()), " "); got != "DEMO 6 1 180/901 5m0s 3 1 1 0 0" {
		t.Fatal(got)
	}
}

func TestPollStops(t *testing.T) {
	for _, status := range []quoteStatus{401, 403, 429} {
		var out strings.Builder
		calls := 0
		err := runPoll(t.Context(), &out, func(context.Context, string) (Quote, error) {
			calls++
			return Quote{}, status
		})
		if err == nil || calls != 1 || !strings.Contains(out.String(), "requests=1/300") || (status == 429) != strings.Contains(out.String(), "HTTP429=1") {
			t.Fatal(err, out.String())
		}
	}
}

func TestPollTimeoutAndCancel(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, stop := context.WithCancel(t.Context())
		defer stop()
		var out strings.Builder
		calls := 0
		err := runPoll(ctx, &out, func(request context.Context, symbol string) (Quote, error) {
			calls++
			if calls == 1 {
				<-request.Done()
				return Quote{}, errors.New("private response")
			}
			stop()
			return Quote{}, context.Canceled
		})
		got := strings.Join(strings.Fields(out.String()), " ")
		if err != context.Canceled || calls != 2 || strings.Contains(got, "private") || !strings.Contains(got, "AAPL 0 0 - - 0 0 0 1 0") {
			t.Fatal(err, got)
		}
	})
}
