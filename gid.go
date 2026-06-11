package main

import "fmt"

func Count(s string) map[rune]int {
	count := make(map[rune]int)

	for _, r := range s {
		count[r]++
	}
	return count
}

func main() {
	result := Count("hello")
	fmt.Println(result)
}
