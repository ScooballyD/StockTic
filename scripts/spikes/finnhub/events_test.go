package main

import (
	"strings"
	"testing"
	"time"
)

func TestTradeBatch(t *testing.T) {
	symbols := []string{"DEMO", "TEST", "QUIET"}
	s := newStats(symbols)
	now := time.UnixMilli(1700000000100)
	for _, msg := range []string{
		`{"type":"ping"}`,
		`{"type":"trade","data":[
   {"s":"DEMO","p":1.25,"t":1700000000000},
   {"s":"DEMO","p":2,"t":1699999999999},
   {"s":"DEMO","p":3,"t":1700000000000},
   {"s":"DEMO","p":4,"t":1700000000101},
   {"s":"DEMO","p":0,"t":1700000000099},
   {"s":"DEMO","p":5,"t":1700000000},
   {"s":"UNKNOWN","p":9,"t":1700000000000},
   {"s":"TEST","p":2,"t":1700000000090}
  ]}`,
		`{bad`,
	} {
		if err := s.observe([]byte(msg), now); err != nil {
			t.Fatal(err)
		}
	}
	if s.latest["DEMO"].Price != "1.25" || s.accepted != 2 || s.invalid != 4 || s.nonNewer != 2 || s.future != 1 || s.heartbeats != 1 {
		t.Fatalf("unexpected batch results: %+v", s)
	}
	var out strings.Builder
	s.report(&out, symbols)
	for _, want := range []string{"2/3", "[QUIET]", "p50=10ms p95=100ms"} {
		if !strings.Contains(out.String(), want) {
			t.Error(out.String())
		}
	}
}

func TestFutureDiagnostics(t *testing.T) {
	symbols := []string{"DEMO", "TEST", "QUIET"}
	s := newStats(symbols)
	now := time.UnixMilli(1700000000000)
	msg := `{"type":"trade","data":[
		{"s":"DEMO","p":1,"t":1700000000700},
		{"s":"DEMO","p":2,"t":1700000000001},
		{"s":"TEST","p":3,"t":1700000000500}
	]}`
	if err := s.observe([]byte(msg), now); err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	s.report(&out, symbols)
	for _, want := range []string{"Symbols observed: 0/3", "future=3", "2 symbols", "min=1ms p50=500ms p95=700ms max=700ms"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("missing %q in %s", want, out.String())
		}
	}
	if s.accepted != 0 || len(s.ages) != 0 {
		t.Fatal("future trades affected accepted statistics")
	}
}

func TestQuietStream(t *testing.T) {
	s := newStats([]string{"DEMO"})
	if err := s.observe([]byte(`{"type":"ping"}`), time.Now()); err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	s.report(&out, []string{"DEMO"})
	if s.accepted != 0 || !strings.Contains(out.String(), "0/1") || strings.Contains(out.String(), "p95") {
		t.Fatal(out.String())
	}
	if err := s.observe([]byte(`{"type":"error","msg":"private message"}`), time.Now()); err != errRejected {
		t.Fatal("expected sanitized rejection")
	}
}
