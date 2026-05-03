package main

import "strings"

func RenderLine(input string, banner map[rune][]string) []string {

	output := make([]string, 8)

	for row := 0; row < 8; row++ {

		var builder strings.Builder

		for _, line := range input {
			ask, ok := banner[line]
			if !ok {
				continue
			}

			builder.WriteString(ask[row])
		}
		output[row] = builder.String()

	}
	return output
}
