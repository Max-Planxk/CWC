package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

func runInteractive() {
	scanner := bufio.NewScanner(os.Stdin)

	read := func(prompt string) (string, bool) {
		fmt.Print(prompt)
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				fmt.Fprintln(os.Stderr, err)
			}
			return "", false
		}
		return strings.TrimSpace(scanner.Text()), true
	}

	fmt.Println("╔══════════════════════════════╗")
	fmt.Println("║       CWC | Site Check       ║")
	fmt.Println("╚══════════════════════════════╝")

	for {
		fmt.Println("\n1. Check website URLs")
		fmt.Println("2. Check URLs from a file")
		fmt.Println("3. Exit")

		choice, ok := read("Select an option: ")
		if !ok || choice == "3" {
			return
		}

		var urls []string

		switch choice {
		case "1":
			line, ok := read("Enter URLs (space separated): ")
			if !ok {
				return
			}
			urls = strings.Fields(line)
		case "2":
			path, ok := read("Enter URL file path: ")
			if !ok {
				return
			}
			var err error
			urls, err = readURLs(path)
			if err != nil {
				fmt.Println("Cannot read file:", err)
				continue
			}
		default:
			fmt.Println("Invalid option.")
			continue
		}

		if len(urls) == 0 {
			fmt.Println("No URLs provided.")
			continue
		}

		workers := 5
		value, ok := read("Concurrent workers [5]: ")
		if !ok {
			return
		}
		if value != "" {
			n, err := strconv.Atoi(value)
			if err != nil || n < 1 {
				fmt.Println("Enter a positive integer.")
				continue
			}
			workers = n
		}

		timeout := 5 * time.Second
		value, ok = read("Request timeout [5s]: ")
		if !ok {
			return
		}
		if value != "" {
			d, err := time.ParseDuration(value)
			if err != nil || d <= 0 {
				fmt.Println("Invalid timeout. Example: 3s or 500ms.")
				continue
			}
			timeout = d
		}

		fmt.Printf("\nChecking %d websites...\n\n", len(urls))
		runBatch(urls, workers, timeout)
	}
}
