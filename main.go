package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"
	"time"
)

func main() {
	workers := flag.Int("workers", 5, "Maximum concurrent checks")
	timeout := flag.Duration("timeout", 5*time.Second, "HTTP request timeout")
	file := flag.String("file", "", "Path to a URL list")
	flag.Parse()

	urls := flag.Args()

	if *file != "" {
		fileURLs, err := readURLs(*file)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Cannot read URL file:", err)
			os.Exit(2)
		}
		urls = append(urls, fileURLs...)
	}

	if len(urls) == 0 || *workers < 1 || *timeout <= 0 {
		fmt.Fprintln(os.Stderr, "Provide URLs, positive workers and timeout.")
		flag.Usage()
		os.Exit(2)
	}

	start := time.Now()
	client := &http.Client{Timeout: *timeout}
	defer client.CloseIdleConnections()

	results := runChecks(client, urls, *workers)
	healthy, httpErrors, requestErrors := 0, 0, 0

	for result := range results {
		switch {
		case result.Err != nil:
			requestErrors++
			fmt.Printf("REQUEST ERROR | %s | %v\n", result.URL, result.Err)
		case result.StatusCode >= 200 && result.StatusCode < 300:
			healthy++
			fmt.Printf("HEALTHY | %s | HTTP %d | %v\n",
				result.URL, result.StatusCode, result.Duration)
		default:
			httpErrors++
			fmt.Printf("HTTP ERROR | %s | HTTP %d | %v\n",
				result.URL, result.StatusCode, result.Duration)
		}
	}

	fmt.Printf("\nChecked %d | Healthy: %d | HTTP errors: %d | Request errors: %d | Total: %v\n",
		len(urls), healthy, httpErrors, requestErrors, time.Since(start))
}
