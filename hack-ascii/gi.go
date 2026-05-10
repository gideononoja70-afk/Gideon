package main

import (
	"fmt"
	"strings"
)

func main() {
	s := ""
	for i := 0; i < 100; i++ {
		var builder strings.Builder
		fmt.Println(s)

		builder.WriteString("go ")
		fmt.Println(builder.String())
	}
}
