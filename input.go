package main

import (
	"bufio"
	"os"
	"strings"
)

func readURLs(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var urls []string
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		urls = append(urls, line)
	}

	return urls, scanner.Err()
}

/*bufio.Scanner reads one line at a time, skipping blank lines and comments.
append() adds a URL to our slice, and the function returns an error if opening or reading the file fails.*/
