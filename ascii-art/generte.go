package main

import "strings"

func Generate(input string, banner []string) string {
	lines := strings.Split(input, "\n")
	var result []string
	for _, line := range lines {
		for row := 0; row < 8; row++ {
			Line := ""

			for _, ch := range line {
				start := (int(ch) - 32) * 9
				Line += banner[start+row]
			}

			result = append(result, Line)
		}
	}

	return strings.Join(result, "\n")
}
