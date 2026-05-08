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

	data, err := loadStandard("standard.txt")
	if err != nil {
		fmt.Println("error")
	}

	line := strings.Split(input, "\n")

	for _, r := range line {

		for row := 0; row < 8; row++ {
			for _, nin := range r {

				ask, ok := data[nin]
				if !ok {

					continue
				}

				fmt.Print(ask[row])
			}

			fmt.Println()
		}
	}
}
