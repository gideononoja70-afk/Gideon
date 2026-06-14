package main

import "strings"

func Generate(input string, banner []string) string {
	lines := strings.Split(input, "\n")

	var result []string

	for _, line := range lines {
		if line == "" {
			result = append(result, "")
			continue
		}

		for row := 0; row < 8; row++ {
			var rendered string

			for _, ch := range line {
				start := (int(ch) - 32) * 9
				rendered += banner[start+row]
			}

			result = append(result, rendered)
		}
	}

	return strings.Join(result, "\n")
}
