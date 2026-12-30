package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

// Finnhub requires the token in its WebSocket URL. Never log the URL,
// a raw handshake error or a provider message (which can echo input).
func streamSession(ctx context.Context, out io.Writer, endpoint, key string, symbols []string, stats *streamStats, comparison *quoteComparison) error {
	setup, done := context.WithTimeout(ctx, 10*time.Second)
	defer done()
	opts := &websocket.DialOptions{HTTPClient: &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
	conn, resp, err := websocket.Dial(setup, endpoint+"?token="+url.QueryEscape(key), opts)
	if err != nil {
		if resp != nil && resp.StatusCode < 500 {
			fmt.Fprintf(out, "Handshake refused: HTTP %d\n", resp.StatusCode)
			return errRejected
		}
		return errDisconnected
	}
	defer conn.CloseNow()
	conn.SetReadLimit(1 << 20)
	for _, symbol := range symbols {
		if err := wsjson.Write(setup, conn, map[string]string{"type": "subscribe", "symbol": symbol}); err != nil {
			return errDisconnected
		}
	}
	done()
	fmt.Fprintf(out, "Connected. Requested %d subscriptions. Waiting for observations.\n", len(symbols))

	// Ping checks connectivity even when no symbols trade. The reader handles
	// pong frames. Stop and join the ping goroutine before reconnecting.
	readCtx, cancel := context.WithCancel(ctx)
	if comparison != nil && !comparison.failed {
		finish := comparison.start(readCtx, key, stats, out)
		defer finish()
	}
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		ticker := time.NewTicker(20 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-readCtx.Done():
				return
			case <-ticker.C:
				probe, finish := context.WithTimeout(readCtx, 5*time.Second)
				err := conn.Ping(probe)
				finish()
				if err != nil {
					cancel()
					return
				}
			}
		}
	}()
	defer func() { cancel(); <-stopped }()
	first := stats.accepted
	for {
		_, data, err := conn.Read(readCtx)
		if err != nil {
			if websocket.CloseStatus(err) == websocket.StatusPolicyViolation {
				return errRejected
			}
			return errDisconnected
		}
		if err := stats.observe(data, time.Now()); err != nil {
			return err
		}
		if first >= 0 && stats.accepted > first {
			fmt.Fprintln(out, "First newer trade observed on this connection.")
			first = -1
		}
	}
}
