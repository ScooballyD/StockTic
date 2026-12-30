package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestExperimentModes(t *testing.T) {
	original := slices.Clone(watchlistSymbols)
	spy, err := selectSymbols(true, false, true, false, false)
	if err != nil || !slices.Equal(spy, []string{"SPY"}) {
		t.Fatal(spy, err)
	}
	reversed, err := selectSymbols(true, true, false, true, false)
	if err != nil || len(reversed) != 20 {
		t.Fatal(reversed, err)
	}
	for i, symbol := range original {
		if reversed[19-i] != symbol {
			t.Fatal(reversed)
		}
	}
	normal, err := selectSymbols(true, true, false, false, true)
	if err != nil || !slices.Equal(normal, original) {
		t.Fatal(normal, err)
	}
	for _, flags := range [][5]bool{{true, true, true, false, false}, {true, false, false, true, false}, {false, true, false, false, true}} {
		if _, err := selectSymbols(flags[0], flags[1], flags[2], flags[3], flags[4]); err == nil {
			t.Fatal("accepted incompatible flags", flags)
		}
	}
}

func TestQuoteProgress(t *testing.T) {
	var p quoteProgress
	for _, ts := range []int64{10, 10, 9, 11, 13} {
		p.record(ts, 12)
	}
	if p.samples != 4 || p.advances != 1 || p.future != 1 || p.latest != 11 {
		t.Fatal(p)
	}
}

func TestComparisonStopsOnLimit(t *testing.T) {
	var requests int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("symbol") != comparisonSymbols[requests%4] {
			t.Error("wrong order")
		}
		requests++
		if requests == 6 {
			http.Error(w, "private", 429)
			return
		}
		fmt.Fprintf(w, `{"c":1,"t":%d}`, requests)
	}))
	defer server.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	c := quoteComparison{endpoint: server.URL}
	progress := make([]quoteProgress, 4)
	reason := c.poll(ctx, "dummy", progress, time.Millisecond)
	if !c.failed || reason != "Finnhub returned HTTP 429" || progress[0].advances != 1 || progress[3].samples != 1 {
		t.Fatal(reason, progress)
	}
}

func TestComparisonWindow(t *testing.T) {
	started := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-r.Context().Done()
	}))
	defer server.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	c := quoteComparison{endpoint: server.URL}
	stats := newStats(watchlistSymbols)
	stats.newerBySymbol["SPY"] = 10
	var out strings.Builder
	finish := c.start(ctx, "dummy", stats, &out)
	select {
	case <-started:
	case <-ctx.Done():
		t.Fatal("poll never started")
	}
	stats.newerBySymbol["SPY"]++
	cancel()
	finish()
	if c.failed || !strings.Contains(out.String(), "SPY | REST samples=0 advances=0 future=0 | WS newer=1") {
		t.Fatal(out.String())
	}
}
