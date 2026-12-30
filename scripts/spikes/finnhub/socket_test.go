package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

func TestReconnectAndResubscribe(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	const key = "dummy +/&"
	var connections atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("token") != key {
			t.Error("missing or incorrectly escaped token")
			w.WriteHeader(401)
			return
		}
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer conn.CloseNow()
		attempt := connections.Add(1)
		for _, want := range watchlistSymbols {
			var req map[string]string
			if err := wsjson.Read(ctx, conn, &req); err != nil {
				t.Error(err)
				return
			}
			if req["type"] != "subscribe" || req["symbol"] != want {
				t.Error("unexpected subscription")
				return
			}
		}
		// Drop the first connection, then send newer data on the replacement.
		msg := fmt.Sprintf(`{"type":"trade","data":[{"s":"AAPL","p":1,"t":170000000000%d}]}`, attempt)
		if err := conn.Write(ctx, websocket.MessageText, []byte(msg)); err != nil {
			t.Error(err)
			return
		}
		if attempt == 2 {
			if err := conn.Write(ctx, websocket.MessageText, []byte(`{"type":"error","msg":"private"}`)); err != nil {
				t.Error(err)
			}
		}
	}))
	defer server.Close()
	var out strings.Builder
	err := runStream(ctx, &out, watchlistSymbols, 0, func(ctx context.Context, s *streamStats) error {
		return streamSession(ctx, &out, server.URL, key, watchlistSymbols, s, nil)
	})
	log := out.String()
	if err != errRejected || connections.Load() != 2 || !strings.Contains(log, "newer=2") || !strings.Contains(log, "1/20") || strings.Contains(log, "private") || strings.Contains(log, "dummy") {
		t.Fatalf("err=%v connections=%d output=%s", err, connections.Load(), log)
	}
}

func TestHandshakeFailure(t *testing.T) {
	for _, code := range []int{302, 401, 403, 429} {
		var calls atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			calls.Add(1)
			w.Header().Set("Location", "/redirect")
			http.Error(w, "private", code)
		}))
		var out strings.Builder
		err := streamSession(t.Context(), &out, server.URL, "dummy", watchlistSymbols, newStats(watchlistSymbols), nil)
		server.Close()
		if calls.Load() != 1 || err != errRejected || out.String() != fmt.Sprintf("Handshake refused: HTTP %d\n", code) {
			t.Fatal(code, err, out.String())
		}
	}
}

func TestCancelQuietSocket(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	done := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer close(done)
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer conn.CloseNow()
		if _, _, err := conn.Read(ctx); err != nil {
			t.Error(err)
			return
		}
		cancel()
		// Client must release the socket when the reader is interrupted.
		wait, stop := context.WithTimeout(t.Context(), time.Second)
		defer stop()
		conn.Read(wait)
		if wait.Err() != nil {
			t.Error("connection left open")
		}
	}))
	defer server.Close()
	symbols := []string{"DEMO"}
	err := runStream(ctx, io.Discard, symbols, 0, func(ctx context.Context, s *streamStats) error {
		return streamSession(ctx, io.Discard, server.URL, "dummy", symbols, s, nil)
	})
	if err != nil || ctx.Err() != context.Canceled {
		t.Fatal(err, ctx.Err())
	}
	<-done
}
