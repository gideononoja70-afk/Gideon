package main

import (
	"errors"
	"os"
	"strings"
)

func LoadBanner(filename string) ([]string, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, errors.New("error")
	}

	lines := strings.Split(string(data), "\n")

	return lines, nil
}
