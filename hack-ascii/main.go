package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {

	if len(os.Args) != 2 {
		return
	}

	input := os.Args[1]

	for row := 0; row < 8; row++ {

		data, err := os.ReadFile("standard.txt")
		if err != nil {
			fmt.Println("error")
		}

		lines := strings.Split(string(data), "\n")

		for _, r := range input {

			n := int(r)
			t := n - 32
			l := t * 9

			char := lines[l : l+8]
			fmt.Print(char[row])
		}
		fmt.Println()

	}
}
