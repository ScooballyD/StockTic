package main

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestRetryPolicy(t *testing.T) {
	for _, tc := range []struct {
		name     string
		failure  error
		attempts int
	}{
		{"disconnect", errDisconnected, 4},
		{"rejected", errRejected, 1},
		{"unknown", errors.New("private URL"), 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out strings.Builder
			calls := 0
			err := runStream(t.Context(), &out, []string{"DEMO"}, 0, func(context.Context, *streamStats) error {
				calls++
				return tc.failure
			})
			if err == nil || calls != tc.attempts || strings.Contains(out.String()+err.Error(), "private URL") {
				t.Fatal(calls, err)
			}
		})
	}
}

func TestCancelDuringBackoff(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	calls := 0
	var out strings.Builder
	err := runStream(ctx, &out, []string{"DEMO"}, time.Second, func(context.Context, *streamStats) error {
		calls++
		return errDisconnected
	})
	if err != nil || calls != 1 || !strings.Contains(out.String(), "stale") {
		t.Fatal(calls, out.String())
	}
}
