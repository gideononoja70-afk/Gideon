package main

import "strings"

func GenerateArt(input string, banner map[rune][]string) string {
	if input == "" {
		return ""
	}

	parts := strings.Split(input, `\n`)

	var result strings.Builder

	for i, part := range parts {

		if part == "" {

			if i == len(parts)-1 && len(parts) > 1 && parts[i-1] != "" {

				for j := 0; j < 8; j++ {
					result.WriteByte('\n')
				}

				continue
			}

			// normal blank line
			if i < len(parts)-1 {
				result.WriteByte('\n')
			}

			continue
		}

		// render normal text
		for _, row := range RenderLine(part, banner) {
			result.WriteString(row)
			result.WriteByte('\n')
		}
	}

	return result.String()
}
