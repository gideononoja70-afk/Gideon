// CodeCrafters — Operation Gopher Protocol
// Module: String Transformer
// Author: Gideon Onoja
// Squad: [Your Squad Name]

package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("SENTINEL STRING TRANSFORMER — ONLINE")
	fmt.Println("──────────────────────────────────────")

	for {
		fmt.Print("> ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		if input == "" {
			continue
		}

		if strings.ToLower(input) == "exit" {
			fmt.Println("Shutting down String Transformer. Goodbye.")
			return
		}

		parts := strings.Fields(input)
		command := strings.ToLower(parts[0])

		if len(parts) < 2 {
			fmt.Printf("✗ No text provided. Usage: %s <text>\n", command)
			continue
		}

		text := strings.Join(parts[1:], " ")
		var result string

		switch command {
		case "upper":
			result = toUpper(text)
		case "lower":
			result = toLower(text)
		case "cap":
			result = capitalize(text)
		case "title":
			result = titleCase(text)
		case "snake":
			result = snakeCase(text)
		case "reverse":
			result = reverseWords(text)
		default:
			fmt.Printf(
				"✗ Unknown command: \"%s\"\nValid commands: upper, lower, cap, title, snake, reverse, exit\n",
				command,
			)
			continue
		}

		fmt.Println("→", result)
	}
}

func toUpper(text string) string {
	return strings.ToUpper(text)
}

func toLower(text string) string {
	return strings.ToLower(text)
}

func capitalize(text string) string {
	return text
}

func titleCase(text string) string {
	return text
}

func snakeCase(text string) string {
	return text
}

func reverseWords(text string) string {
	return text
}
