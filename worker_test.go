package main

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

func TestWorkerLimit(t *testing.T) {
	var mu sync.Mutex
	active, peak := 0, 0

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			mu.Lock()
			active++
			if active > peak {
				peak = active
			}
			mu.Unlock()

			time.Sleep(50 * time.Millisecond)

			mu.Lock()
			active--
			mu.Unlock()
			w.WriteHeader(http.StatusOK)
		},
	))
	defer server.Close()

	urls := []string{
		server.URL + "/a", server.URL + "/b",
		server.URL + "/c", server.URL + "/d",
	}

	count := 0
	for result := range runChecks(server.Client(), urls, 2) {
		if result.Err != nil || result.StatusCode != 200 {
			t.Fatalf("unexpected result: %+v", result)
		}
		count++
	}

	mu.Lock()
	observedPeak := peak
	mu.Unlock()

	if count != len(urls) || observedPeak > 2 {
		t.Fatalf("count=%d, peak=%d; expected 4 results and at most 2 active requests",
			count, observedPeak)
	}
}

func BenchmarkRunChecks(b *testing.B) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			time.Sleep(250 * time.Millisecond)
			w.WriteHeader(http.StatusOK)
		},
	))
	defer server.Close()

	urls := []string{
		server.URL + "/a", server.URL + "/b", server.URL + "/c",
	}

	for _, tc := range []struct {
		name    string
		workers int
	}{{"sequential", 1}, {"concurrent", 3}} {
		b.Run(tc.name, func(b *testing.B) {
			client := server.Client()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				count := 0
				for result := range runChecks(client, urls, tc.workers) {
					if result.Err != nil || result.StatusCode != 200 {
						b.Fatal("HTTP check failed")
					}
					count++
				}
				if count != len(urls) {
					b.Fatal("missing results")
				}
			}
		})
	}
}
