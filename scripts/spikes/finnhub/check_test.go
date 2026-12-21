package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestInspect(t *testing.T) {
	now := time.Unix(1700000010, 0)
	for _, tc := range []struct {
		name               string
		price, prev, d, dp json.Number
		want               string
		agrees             bool
	}{
		{"rise", "105", "100", "5", "5", "change=5.00 (5.00%)", true},
		{"fall", "95", "100", "-5", "-5", "change=-5.00 (-5.00%)", true},
		{"flat", "100", "100", "0", "0", "change=0.00 (0.00%)", true},
		{"different units", "201", "200", "1", "0.5", "change=1.00 (0.50%)", true},
		{"round once", "1.005", "1", "0.005", "0.5", "change=0.01 (0.50%)", true},
		{"missing close", "99", "", "", "", "change=unavailable", false},
		{"zero close", "99", "0", "", "", "change=unavailable", false},
		{"missing change", "99", "99", "", "", "d=unavailable dp=unavailable", false},
		{"disagree", "101", "100", "1", "2", "d=match dp=mismatch", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q := Quote{Current: tc.price, PreviousClose: tc.prev, Change: tc.d, Percent: tc.dp, Timestamp: 1700000000}
			got, ok := inspect(q, now)
			if ok != tc.agrees || !strings.Contains(got, tc.want) || !strings.Contains(got, "age=10s") {
				t.Fatal(got, ok)
			}
		})
	}
	if got, ok := inspect(Quote{Timestamp: now.UnixMilli()}, now); ok || !strings.Contains(got, "timestamp") {
		t.Fatal(got)
	}
}

func TestWatchlist(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"c":105,"pc":100,"d":5,"dp":5,"t":1700000000}`)
	}))
	defer server.Close()
	seen := map[string]bool{}
	var out strings.Builder
	var waited time.Duration
	ok := checkWatchlist(&out, func(symbol string) (Quote, error) {
		seen[symbol] = true
		return fetchQuoteAt(server.URL, "dummy", symbol)
	}, func(d time.Duration) { waited += d })
	if !ok || len(seen) != 20 || waited != 19*time.Second || !strings.Contains(out.String(), "20/20 received") {
		t.Fatal(out.String())
	}
}

func TestStopOnRejection(t *testing.T) {
	for _, code := range []quoteStatus{401, 403, 429} {
		calls := 0
		var out strings.Builder
		ok := checkWatchlist(&out, func(string) (Quote, error) { calls++; return Quote{}, code }, func(time.Duration) {})
		if ok || calls != 1 {
			t.Fatal(code, calls)
		}
	}
}
