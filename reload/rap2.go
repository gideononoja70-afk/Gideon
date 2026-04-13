package main

import (
	"strconv"
	"strings"
)

func cap2(s string) string {
	t := strings.Fields(s)
	for i := 0; i < len(t); i++ {
		if strings.HasPrefix(t[i], "(cap") {

			r := strings.TrimSuffix(t[i+1], ")")
			n, _ := strconv.Atoi(r)

			for j := 1; j <= n; j++ {

				t[i-j] = strings.Title(strings.ToLower(t[i-j]))

			}
			t = append(t[:i], t[i+2:]...)
			i--
		}

	}
	return strings.Join(t, " ")
}
