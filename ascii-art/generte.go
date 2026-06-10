package main

import "strings"

func Generate(input string, banner []string) string {
	if input == "" {
		return ""
	}

	lines := strings.Split(input, "\n")
	var result []string

	for _, line := range lines {
		for row := 0; row < 8; row++ {
			var builder strings.Builder

			for _, ch := range line {
				start := (int(ch) - 32) * 9
				builder.WriteString(banner[start+row])
			}

			result = append(result, builder.String())
		}
	}

	return strings.Join(result, "\n")
}
