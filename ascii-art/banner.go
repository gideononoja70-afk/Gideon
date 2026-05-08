package main

import (
	"errors"
	"os"
	"strings"
)

func loadStandard(filename string) (map[rune][]string, error) {

	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, errors.New("error")

	}

	line := strings.Split(string(data), "\n")

	if len(line) != 855 {
		return nil, errors.New("error")
	}

	gideon := make(map[rune][]string)
	ascii := rune(32)
	for i := 1; i < len(line); i += 9 {

		if ascii > 126 {
			break
		}

		gideon[ascii] = line[i : i+8]
		ascii++
	}

	if len(gideon) != 95 {
		return nil, errors.New("error")
	}

	return gideon, nil
}
