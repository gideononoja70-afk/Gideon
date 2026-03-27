package main

import (
	"fmt"
	"strconv"
)

func converter(word string, base int) (int64, error) {

	num, err := strconv.ParseInt(word, base, 64)

	if err != nil {
		return 0, err
	}
	return num, nil
}

func main() {
	fmt.Println(converter("FF", 16))
	fmt.Println(converter("255", 2))
}



func main() {
	var letter string
	var base int
	fmt.Println("enter")
	fmt.Scanln(&letter)
	fmt.Println("base")
	fmt.Scanln(&base)
	if base == "10" {
		
	}
	answer, _ := name(letter, base)
	fmt.Println(answer)
