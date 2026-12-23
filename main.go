package main

import (
	"fmt"
	"net/http"
	"os"
	"time"
)

func checkWebsite(url string) {
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	start := time.Now()
	response, err := client.Get(url)
	elapsed := time.Since(start)

	if err != nil {
		fmt.Printf("FAILED | %s | %v\n", url, err)
		return
	}
	defer response.Body.Close()

	status := "FAILED"
	if response.StatusCode >= 200 && response.StatusCode < 300 {
		status = "HEALTHY"
	}

	fmt.Printf("%s | %s | HTTP %d | %v\n",
		status, url, response.StatusCode, elapsed)
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run . <url>")
		return
	}

	checkWebsite(os.Args[1])
}
