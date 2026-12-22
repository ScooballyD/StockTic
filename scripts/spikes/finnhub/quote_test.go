package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFetchQuote(t *testing.T) {
	const valid = `{"c":105.25,"pc":100,"t":1700000000}`
	cases := []struct {
		name    string
		status  int
		body    string
		wantErr bool
	}{
		{"valid", 200, valid, false},
		{"missing close", 200, `{"c":105.25,"t":1700000000}`, false},
		{"unauthorized", 401, valid, true},
		{"rate limited", 429, valid, true},
		{"malformed", 200, `{`, true},
		{"trailing junk", 200, valid + "oops", true},
		{"zero price", 200, `{"c":0,"t":1700000000}`, true},
		{"missing time", 200, `{"c":105.25}`, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "GET" || r.URL.RawQuery != "symbol=DEMO" ||
					r.Header.Get("X-Finnhub-Token") != "dummy" {
					t.Error("unexpected method, query, or token")
				}
				w.WriteHeader(tc.status)
				io.WriteString(w, tc.body)
			}))
			defer server.Close()

			q, err := fetchQuoteAt(server.URL, "dummy", "DEMO")
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v, wantErr = %v", err, tc.wantErr)
			}
			if err == nil && (q.Current != "105.25" || q.Timestamp != 1700000000 ||
				(tc.body == valid && q.PreviousClose != "100") ||
				(tc.body != valid && positive(q.PreviousClose))) {
				t.Errorf("unexpected quote: %+v", q)
			}
		})
	}
}
