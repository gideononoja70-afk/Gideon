package main

import (
	"fmt"
	"strconv"
)

func gid(s string) (int64, error) {
	return strconv.ParseInt(s, 16, 64)
}

func gideon(n string) (int64, error) {
	return strconv.ParseInt(n, 2, 64)
}

func main() {
	for {
		var input string
		var base int

		fmt.Println("Enter base (or exit ): ")
		fmt.Scanln(&base)

		fmt.Println("what do you want to convert: ")
		fmt.Println(" [1] hexdecimal - decimal")
		fmt.Println(" [2] binary - decimal")
		fmt.Println(" [3] decimal - hex&bin")
		fmt.Scanln(&input)

		switch input {

		case "1":
			var value string
			fmt.Print("Enter the value you want to convert:  ")
			fmt.Scanln(&value)
			if value != "1E" {
				fmt.Println("not a hex")
				return
			}
			answer, _ := gid(value)
			fmt.Println(answer)

		case "2":
			var value string
			fmt.Print("Enter the value you want to convert:  ")
			fmt.Scanln(&value)
			if value != "10" {
				fmt.Println("not a bin")
				return
			}
			answer, _ := gideon(value)
			fmt.Println(answer)
		case "exit":
			fmt.Println("good bye")
			return
		}
	}
}
