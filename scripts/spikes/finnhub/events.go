package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"time"
)

// These are observed events, not verified last-sale prices. Condition codes
// need a separate eligibility review before any production display.
type trade struct {
	Symbol string      `json:"s"`
	Price  json.Number `json:"p"`
	Millis int64       `json:"t"`
}

const sampleLimit = 10_000

type streamStats struct {
	latest        map[string]trade
	ages          []int64
	leads         []int64
	futureSymbols map[string]bool
	newerBySymbol map[string]int

	messages, heartbeats                int
	accepted, invalid, nonNewer, future int
}

func newStats(symbols []string) *streamStats {
	s := &streamStats{latest: make(map[string]trade), futureSymbols: make(map[string]bool), newerBySymbol: make(map[string]int)}
	for _, symbol := range symbols {
		s.latest[symbol] = trade{}
	}
	return s
}

var errRejected = errors.New("provider reported an error; check account and subscriptions")

// One reader owns all state. A heartbeat says nothing about a specific symbol.
func (s *streamStats) observe(data []byte, received time.Time) error {
	var msg struct {
		Type string          `json:"type"`
		Data json.RawMessage `json:"data"`
	}
	s.messages++
	if json.Unmarshal(data, &msg) != nil {
		s.invalid++
		return nil
	}
	switch msg.Type {
	case "ping":
		s.heartbeats++
		return nil
	case "error":
		return errRejected
	case "trade":
		// Decode the batch below only after checking for provider errors.
	default:
		s.invalid++
		return nil
	}
	var batch []json.RawMessage
	if json.Unmarshal(msg.Data, &batch) != nil || len(batch) == 0 {
		s.invalid++
		return nil
	}
	for _, raw := range batch {
		var t trade
		if json.Unmarshal(raw, &t) != nil || !positive(t.Price) || t.Millis < 1_000_000_000_000 {
			s.invalid++
			continue
		}
		prev, ok := s.latest[t.Symbol]
		if !ok {
			s.invalid++
			continue
		}
		if t.Millis > received.UnixMilli() {
			s.future++
			s.futureSymbols[t.Symbol] = true
			if len(s.leads) < sampleLimit {
				s.leads = append(s.leads, t.Millis-received.UnixMilli())
			}
			continue
		}
		// Multiple trades can share a millisecond. Don't call ties duplicates.
		if t.Millis <= prev.Millis {
			s.nonNewer++
			continue
		}
		s.latest[t.Symbol] = t
		s.accepted++
		s.newerBySymbol[t.Symbol]++
		// Bound memory even for a long or unusually busy experiment.
		if len(s.ages) < sampleLimit {
			s.ages = append(s.ages, received.UnixMilli()-t.Millis)
		}
	}
	return nil
}

func (s *streamStats) report(out io.Writer, symbols []string) {
	var quiet []string
	for _, symbol := range symbols {
		if s.latest[symbol].Millis == 0 {
			quiet = append(quiet, symbol)
		}
	}
	fmt.Fprintf(out, "Symbols observed: %d/%d | messages=%d heartbeats=%d newer=%d older-or-tied=%d invalid=%d future=%d\n",
		len(symbols)-len(quiet), len(symbols), s.messages, s.heartbeats, s.accepted, s.nonNewer, s.invalid, s.future)
	if len(quiet) > 0 {
		fmt.Fprintln(out, "No usable event observed (subscription unconfirmed):", quiet)
	}
	if n := len(s.leads); n > 0 {
		slices.Sort(s.leads)
		fmt.Fprintf(out, "Future timestamps: %d symbols | ahead of local clock (first %d rejected events): min=%dms p50=%dms p95=%dms max=%dms\n",
			len(s.futureSymbols), n, s.leads[0], s.leads[(n-1)/2], s.leads[(95*n-1)/100], s.leads[n-1])
	}
	if n := len(s.ages); n > 0 {
		slices.Sort(s.ages)
		fmt.Fprintf(out, "Event age at receipt (first %d newer events): p50=%dms p95=%dms\n", n, s.ages[(n-1)/2], s.ages[(95*n-1)/100])
	}
}
