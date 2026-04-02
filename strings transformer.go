package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func reverse(text string) string {
	words := strings.Split(text, " ")

	for i, w := range words {
		r := []rune(w)

		for j := 0; j < len(r)/2; j++ {
			r[j], r[len(r)-1-j] = r[len(r)-1-j], r[j]
		}

		words[i] = string(r)
	}

	return strings.Join(words, " ")
}

func snake(text string) string {

	text = strings.ToLower(text)

	var result []rune

	for _, r := range text {

		if r == ' ' {
			result = append(result, '_')
			continue
		}

		if (r >= 'a' && r <= 'z') ||
			(r >= '0' && r <= '9') ||
			r == '_' {

			result = append(result, r)
		}
	}

	return string(result)
}

func isSmall(word string) int {
	small := []string{
		"a", "an", "the", "and", "but", "or",
		"for", "nor", "on", "at", "to", "by",
		"in", "of", "up", "as", "is", "it",
	}

	for i := 0; i < len(small); i++ {
		if word == small[i] {
			return 1
		}
	}

	return 0
}

func title(text string) string {
	words := strings.Fields(strings.ToLower(text))

	for i := 0; i < len(words); i++ {

		if i == 0 {
			words[i] = strings.Title(words[i])
			continue
		}

		if isSmall(words[i]) == 0 {
			words[i] = strings.Title(words[i])
		}
	}

	return strings.Join(words, " ")
}
func main() {
	for {
		reader := bufio.NewReader(os.Stdin)

		fmt.Print("Enter a word: (exit) ")
		text, _ := reader.ReadString('\n')

		text = strings.TrimSpace(text)

		if text == "exit" {
			fmt.Println("Shutting down String Transformer. Goodbye.")
			break
		}
		if text == "" {
			fmt.Println("ERROR!! ENTER A WORD")
			continue
		}

		var name string

		fmt.Println("________WHAT DO YOU WANT CONVERT______")
		fmt.Println("Low")
		fmt.Println("Up")
		fmt.Println("Cap")
		fmt.Println("reverse")
		fmt.Println("title")
		fmt.Println("snake")

		fmt.Scan(&name)

		switch name {

		case "Low":
			fmt.Println(strings.ToLower(text))

		case "Up":
			fmt.Println(strings.ToUpper(text))
			if name == "  " {
				fmt.Println("error no text provided")
			}

		case "Cap":
			result := strings.Title(strings.ToLower(text))
			fmt.Println(result)

		case "reverse":
			name := reverse(text)
			fmt.Println(name)

		case "snake":
			gid := snake(text)
			fmt.Println(gid)
		case "title":
			bug := title(text)
			fmt.Println(bug)

		default:
			fmt.Println("Invalid option")
		}
	}
}
