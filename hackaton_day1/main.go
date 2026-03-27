package main

import (
	"fmt"
)

func main() {
	for {

		var name1, name2 int
		fmt.Println("enter first number: ")
		fmt.Scan(&name1)

		fmt.Println("enter second number: ")
		fmt.Scan(&name2)

		var gidy string
		fmt.Println("select opration (+, -, *, /, exit): ")
		fmt.Scan(&gidy)

		fmt.Println("help")

		switch gidy {
		default:
			fmt.Println("  🚫🚫 INVALID input entered, enter a value")

		case "+":
			fmt.Println("result: ", name1+name2)
		case "-":
			fmt.Println("result: ", name1-name2)
		case "*":
			fmt.Println("result: ", name1*name2)
		case "/":
			if name2 == 0 {
				fmt.Println("error can't not divide by 0!")
			} else {
				fmt.Println("result: ", name1/name2)
			}
		case "exit":
			fmt.Println("Say Goodbye")
			return
		case "help":
			fmt.Println("to Add use opration +")
			fmt.Println("to sub use opration -")
			fmt.Println("t Mutipy use opration *")
			fmt.Println("to divide use opratin /")

		}

	}
}
