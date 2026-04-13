package main

import (
	"strings"
)

func cap(s string) string {
	n := strings.Fields(s)
	for i := 0; i < len(n); i++ {
		if strings.HasPrefix(n[i], "(cap)") {
			n[i-1] = strings.Title(strings.ToLower(n[i-1]))
			n = append(n[:i], n[i+1:]...)
		}
	}
	return strings.Join(n, " ")
}
