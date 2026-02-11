package main

import (
	"fmt"
	"net/http"
	"os"
	"time"
)

const (
	defaultURL     = "http://localhost:8080/health"
	defaultTimeout = 5 * time.Second
)

func main() {
	url := defaultURL
	if len(os.Args) > 1 {
		url = os.Args[1]
	}

	client := &http.Client{
		Timeout: defaultTimeout,
	}

	resp, err := client.Get(url)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		fmt.Println("Health check: OK")
		os.Exit(0)
	}

	fmt.Fprintf(os.Stderr, "Health check: FAILED (status %d)\n", resp.StatusCode)
	os.Exit(1)
}
