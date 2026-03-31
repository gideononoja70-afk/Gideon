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

func bib(n int) string {
	return strconv.FormatInt(int64(n), 16)
}

func run(n int) string {
	return strconv.FormatInt(int64(n), 2)
}

func main() {
	for {
		var input string
		var base int

		fmt.Println("Enter base : ")
		fmt.Scanln(&base)

		fmt.Println("what do you want to convert: ")
		fmt.Println(" [1] hexdecimal - decimal")
		fmt.Println(" [2] binary - decimal")
		fmt.Println(" [3] decimal - hex")
		fmt.Println("[4] decimal - dec")
		fmt.Println("[exit]")
		fmt.Scanln(&input)

		if input == "exit" {
			fmt.Println("bye")
			break

		}

		switch input {

		case "1":
			var name string
			fmt.Print("Enter the value you want to convert:  ")
			fmt.Scanln(&name)
			result, err := gid(name)
			if err != nil {
				fmt.Println("not a hex")
			}
			fmt.Println(result)

		case "2":
			var value string
			fmt.Print("Enter the value you want to convert:  ")
			fmt.Scanln(&value)
			result, err := gideon(value)
			if err != nil {
				fmt.Println("not a bin")
			}
			fmt.Println(result)
		case "3":
			var num int
			fmt.Print("Enter a dec: ")
			fmt.Scan(&num)
			result := bib(num)
			fmt.Println(result)

		case "4":
			var bas int
			fmt.Print("Enter a dec: ")
			fmt.Scan(&bas)
			result := run(bas)
			fmt.Println(result)

		}

	}
}
