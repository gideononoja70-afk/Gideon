package main

import (
	"errors"
	"fmt"
	"unicode"
)

func nin(s string) string {

	result := "+234-"

	for i := 0; i < len(s); i += 3 {
		if i+3 > len(s) {
			result += s[i:]
		} else {

			result += s[i:i+3] + "-"
		}
	}

	return result
}

func n(s string) (string, error) {

	if s[0] == '0' {
		s = s[1:]
	}

	if len(s) != 10 {
		return "", errors.New("error44")
	}

	for _, r := range s {

		if !unicode.IsDigit(r) {
			return "", errors.New("found a non number")
		}

	}

	return nin(s), nil
}
func main() {

	nin, err := n("09846534467")

	if err != nil {

		fmt.Println(err)
		return
	}

	fmt.Println(nin)
}
