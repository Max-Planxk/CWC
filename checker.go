package main

import (
	"net/http"
	"time"
)

type Result struct {
	URL        string
	StatusCode int
	Duration   time.Duration
	Err        error
}

func checkWebsite(client *http.Client, url string) Result {
	start := time.Now()
	response, err := client.Get(url)

	result := Result{
		URL:      url,
		Duration: time.Since(start),
		Err:      err,
	}

	if err != nil {
		return result
	}

	defer response.Body.Close()
	result.StatusCode = response.StatusCode
	return result
}
