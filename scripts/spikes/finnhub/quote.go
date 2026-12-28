package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Quote contains the market info for ticker
type Quote struct {
	Current       json.Number `json:"c"`
	PreviousClose json.Number `json:"pc"`
	Change        json.Number `json:"d"`
	Percent       json.Number `json:"dp"`
	Timestamp     int64       `json:"t"`
}

const quoteEndpoint = "https://finnhub.io/api/v1/quote"

func fetchQuote(key, symbol string) (Quote, error) {
	return fetchQuoteAt(quoteEndpoint, key, symbol)
}

// Allow tests to supply a local HTTP endpoint
func fetchQuoteAt(endpoint, key, symbol string) (Quote, error) {
	return fetchQuoteContext(context.Background(), endpoint, key, symbol)
}

func fetchQuoteContext(ctx context.Context, endpoint, key, symbol string) (Quote, error) {
	var q Quote

	// Create a GET request with no request body.
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		endpoint,
		nil,
	)

	if err != nil {
		return q, err
	}

	// Specify which stock to retrieve.
	params := req.URL.Query()
	params.Set("symbol", symbol)
	req.URL.RawQuery = params.Encode()

	// Keep credentials out of the request URL.
	req.Header.Set("X-Finnhub-Token", key)

	// Limit request duration and prevent credential forwarding
	// through unexpected redirects.
	client := &http.Client{
		Timeout: 10 * time.Second,

		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	// Send the request to Finnhub
	resp, err := client.Do(req)

	if err != nil {
		return q, fmt.Errorf("quote request failed: %w", err)
	}
	defer resp.Body.Close()

	// A completed request can still return an HTTP error
	if resp.StatusCode != http.StatusOK {
		return q, quoteStatus(resp.StatusCode)
	}

	// Require exactly one JSON value in the response.
	dec := json.NewDecoder(resp.Body)

	if dec.Decode(&q) != nil || dec.Decode(new(any)) != io.EOF {
		return Quote{}, errors.New("could not decode Finnhub quote")
	}

	// Reject incomplete or unusable observations
	if !positive(q.Current) || q.Timestamp <= 0 {
		return Quote{}, errors.New("no usable price or timestamp " + symbol)
	}

	return q, nil
}

type quoteStatus int

func (s quoteStatus) Error() string {
	return fmt.Sprintf("Finnhub returned HTTP %d", s)
}

// positive checks whether a JSON number represents a positive value
func positive(n json.Number) bool {
	value, err := n.Float64()
	return err == nil && value > 0
}
