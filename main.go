package main

import (
	"fmt"
	"net/http"
	"os"
	"sync"
	"time"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run . <url1> <url2> ...")
		return
	}

	urls := os.Args[1:]
	start := time.Now()
	client := &http.Client{Timeout: 5 * time.Second}
	defer client.CloseIdleConnections()

	results := make(chan Result)
	var wg sync.WaitGroup

	for _, url := range urls {
		wg.Add(1)
		go func(url string) {
			defer wg.Done()
			results <- checkWebsite(client, url)
		}(url)
	}

	go func() {
		wg.Wait()
		close(results)
	}()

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
