package main

import "strings"

func GenerateArt(input string, banner map[rune][]string) string {
	if input == "" {
		return ""
	}

	parts := SplitInput(input)

	var result []string

	for i, line := range parts {
		if i != len(parts)-1 && line == "" {
			result = append(result, "")

		} else {
			render := RenderLine(line, banner)
			result = append(result, render...)
		}
		if i != len(parts)-1 && line != "" {
			result = append(result, "")

		}

	}
	return strings.Join(result, "\n")
}
