package main

import (
	"encoding/json"
	"testing"
	"time"
)

// Phase E uses a synthetic calendar. Supply the actual two expected trading
// dates explicitly so a weekend or holiday cannot imply a calendar-day close.
type closeRef struct {
	Date, Source, Basis string
	Price               json.Number
}

type window struct {
	start, end            time.Time
	extended              bool
	latestDate, priorDate string
}

type reading struct {
	price      json.Number
	percent    string
	ext, stale bool
}

// This test-only model receives a previously validated trade for one symbol.
// It never infers a trade's session from its arrival time.
func preview(now time.Time, w window, latest, prior closeRef, event closeRef, observed time.Time) reading {
	current, base := latest, prior
	ext := false
	if latest.Date != w.latestDate {
		current = closeRef{}
	}
	if prior.Date != w.priorDate {
		base = closeRef{}
	}

	if !now.Before(w.start) && now.Before(w.end) && !observed.Before(w.start) &&
		!observed.After(now) && positive(event.Price) {
		current, base = event, current
		ext = w.extended
	}
	result := reading{price: current.Price, percent: "unavailable", ext: ext}
	if current.Source == "" || current.Source != base.Source || current.Basis == "" || current.Basis != base.Basis {
		return result
	}
	if _, pct, ok := changes(current.Price, base.Price); ok {
		result.percent = pct.FloatString(2)
	}
	return result
}

func TestSessionRestart(t *testing.T) {
	// Synthetic Friday close, followed by an extended session and a weekend.
	friday := time.Date(2026, 1, 9, 21, 0, 0, 0, time.UTC)
	after := window{friday, friday.Add(4 * time.Hour), true, "Fri", "Thu"}
	regular := window{friday.Add(-390 * time.Minute), friday, false, "Thu", "Wed"}
	thu := closeRef{"Thu", "synthetic", "A", "100"}
	fri := closeRef{"Fri", "synthetic", "A", "105"}
	trade := closeRef{"Fri", "synthetic", "A", "106"}
	empty := closeRef{}
	closed := reading{"105", "5.00", false, false}
	extended := reading{"106", "0.95", true, false}
	missing := reading{"105", "unavailable", false, false}
	now := friday.Add(time.Minute)
	for _, tc := range []struct {
		name                 string
		w                    window
		at                   time.Time
		latest, prior, event closeRef
		observed             time.Time
		want                 reading
	}{
		{"regular", regular, friday.Add(-time.Minute), thu, empty, trade, friday.Add(-time.Minute), reading{"106", "6.00", false, false}},
		{"closed without extended trade", after, now, fri, thu, empty, time.Time{}, closed},
		{"delayed regular trade", after, now, fri, thu, trade, friday.Add(-time.Second), closed},
		{"extended", after, now, fri, thu, trade, now, extended},
		{"weekend ignores old extended trade", after, now.Add(24 * time.Hour), fri, thu, trade, now, closed},
		{"cold start missing predecessor", after, now, fri, empty, empty, time.Time{}, missing},
		{"rolled reference repeats Friday", after, now, fri, fri, empty, time.Time{}, missing},
		{"extended only needs Friday", after, now, fri, empty, trade, now, extended},
		{"no references", after, now, empty, empty, empty, time.Time{}, reading{"", "unavailable", false, false}},
		{"source mismatch", after, now, fri, closeRef{"Thu", "other", "A", "100"}, empty, time.Time{}, missing},
		{"split basis mismatch", after, now, fri, closeRef{"Thu", "synthetic", "pre-split", "200"}, empty, time.Time{}, missing},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := preview(tc.at, tc.w, tc.latest, tc.prior, tc.event, tc.observed)
			if got != tc.want {
				t.Fatalf("got %+v, want %+v", got, tc.want)
			}
		})
	}

	t.Run("restore both closes and metadata", func(t *testing.T) {
		encoded, err := json.Marshal([2]closeRef{fri, thu})
		if err != nil {
			t.Fatal(err)
		}
		var refs [2]closeRef
		if err := json.Unmarshal(encoded, &refs); err != nil {
			t.Fatal(err)
		}
		restored := preview(now, after, refs[0], refs[1], empty, time.Time{})
		if restored != closed {
			t.Fatal(restored)
		}
	})
	t.Run("disconnect retains EXT until fresh data", func(t *testing.T) {
		last := preview(now, after, fri, thu, trade, now)
		last.disconnect()
		if last != (reading{"106", "0.95", true, true}) {
			t.Fatal(last)
		}
		fresh := preview(now.Add(time.Second), after, fri, thu, trade, now.Add(time.Second))
		if fresh != extended {
			t.Fatal(fresh)
		}
	})
}

// Session closure alone never triggers this transition.
func (r *reading) disconnect() { r.stale = true }
