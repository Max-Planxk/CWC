package main

import (
	"net/http"
	"sync"
)

func runChecks(client *http.Client, urls []string, workers int) <-chan Result {
	jobs := make(chan string)
	results := make(chan Result)
	var wg sync.WaitGroup

	if workers > len(urls) {
		workers = len(urls)
	}

	for i := 0; i < workers; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for url := range jobs {
				results <- checkWebsite(client, url)
			}
		}()
	}

	go func() {
		for _, url := range urls {
			jobs <- url
		}
		close(jobs)
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	return results
}

/*Here we use two channels.
The jobs channel distributes URLs to workers,
and the results channel returns their completed checks.
 <-chan Result means the caller can only receive results, not send values into this channel.*/
