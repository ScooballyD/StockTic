package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	// Read API key from environment variable
	key := strings.TrimSpace(os.Getenv("FINNHUB_API_KEY"))

	// stop execution if credential missing
	if key == "" {
		fmt.Fprintln(os.Stderr, "FINNHUB_API_KEY environment variable is missing")
		os.Exit(1)
	}

	// Confirm the credential exists without exposing its value
	fmt.Println("Finnhub API key is set")
}
