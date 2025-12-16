package main

import (
	"bufio"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
)

func main() {
	fmt.Println(" URL Shortener\n")

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("Enter a URL to shorten (or 'exit' to quit):")
		fmt.Print("> ")

		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		if input == "exit" {
			fmt.Println("\n Goodbye!")
			return
		}

		encoded := url.QueryEscape(input)
		apiURL := "http://tinyurl.com/api-create.php?url=" + encoded

		fmt.Println("\n Sending request to TinyURL API...")

		resp, err := http.Get(apiURL)
		if err != nil {
			fmt.Println(" Network error:", err)
			continue
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			fmt.Println(" Error reading response:", err)
			continue
		}

		result := strings.TrimSpace(string(body))

		if strings.HasPrefix(result, "Error") {
			fmt.Println(" TinyURL error:", result)
			continue
		}

		// All Good
		fmt.Println("\n Shortened successfully!")
		fmt.Println(" Original:", input)
		fmt.Println(" Shortened:", result)
		fmt.Println()
	}
}
