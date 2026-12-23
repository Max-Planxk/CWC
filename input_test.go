package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestReadURLs(t *testing.T) {
	path := filepath.Join(t.TempDir(), "urls.txt")
	contents := "# comment\n\nhttps://example.com\n  https://go.dev  \n"

	if err := os.WriteFile(path, []byte(contents), 0600); err != nil {
		t.Fatal(err)
	}

	got, err := readURLs(path)
	want := []string{"https://example.com", "https://go.dev"}

	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("want %v, got %v, error: %v", want, got, err)
	}
}
