package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"
)

var errDisconnected = errors.New("stream disconnected")

// A session owns one connection. It must close before the next attempt
// because the provider allows only one active connection per key.
func runStream(ctx context.Context, out io.Writer, symbols []string, backoff time.Duration, session func(context.Context, *streamStats) error) error {
	stats := newStats(symbols)
	start := time.Now()
	attempts := 0
	defer func() {
		fmt.Fprintf(out, "Start=%s elapsed=%s connection attempts=%d\n",
			start.UTC().Format(time.RFC3339), time.Since(start).Round(time.Millisecond), attempts)
		stats.report(out, symbols)
	}()
	for attempt := 0; ; attempt++ {
		if ctx.Err() != nil {
			return nil
		}
		attempts++
		err := session(ctx, stats)
		if ctx.Err() != nil {
			return nil
		}
		// Only a transport failure is retryable. Never print a raw dial error:
		// a provider URL may contain credentials.
		if !errors.Is(err, errDisconnected) {
			return errRejected
		}
		if attempt >= 3 {
			return errors.New("stream offline: reconnect limit reached")
		}
		delay := backoff << attempt
		fmt.Fprintf(out, "Offline: retained observations are stale. Retry %d/3 in %s.\n", attempt+1, delay)
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(delay):
		}
	}
}
