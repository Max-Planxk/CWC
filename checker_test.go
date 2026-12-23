package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCheckWebsiteStatus(t *testing.T) {
	for _, code := range []int{200, 403, 404, 500} {
		server := httptest.NewServer(http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(code)
			},
		))

		result := checkWebsite(server.Client(), server.URL)
		server.Close()

		if result.Err != nil || result.StatusCode != code {
			t.Fatalf("want HTTP %d, got %+v", code, result)
		}
	}
}

func TestCheckWebsiteTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			time.Sleep(100 * time.Millisecond)
			w.WriteHeader(http.StatusOK)
		},
	))
	defer server.Close()

	client := server.Client()
	client.Timeout = 10 * time.Millisecond
	result := checkWebsite(client, server.URL)

	if result.Err == nil {
		t.Fatal("expected a timeout error")
	}
}
