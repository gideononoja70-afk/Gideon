package main

import (
	"strings"
)

func up(s string) string {
	n := strings.Fields(s)
	for i := 0; i < len(n); i++ {
		if strings.HasPrefix(n[i], "(up)") {
			n[i-1] = strings.ToUpper(n[i-1])
			n = append(n[:i], n[i+1:]...)
		}
	}
	return strings.Join(n, " ")
}
