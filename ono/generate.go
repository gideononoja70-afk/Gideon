package main

import "strings"

func Generate(input string, banner []string) string {
	line := strings.Split(input, "\n")

	var res []string

	for _, rin := range line {
		if rin == "" {
			res = append(res, "")
			continue
		}

		for row := 0; row < 8; row++ {

			var renderd string
			for _, r := range rin {

				start := (int(r) - 32) * 9

				renderd += banner[start+row]
			}

			res = append(res, renderd)

		}
	}
	return strings.Join(res, "\n")
}
