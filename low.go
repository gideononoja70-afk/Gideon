package main

import (
	"strings"
)

func low(s string) string {
	n := strings.Fields(s)
	for i := 0; i < len(n); i++ {
		if strings.HasPrefix(n[i], "(low)") {
			n[i-1] = strings.ToLower(n[i-1])
			n = append(n[:i], n[i+1:]...)
		}
	}
	return strings.Join(n, " ")
}
