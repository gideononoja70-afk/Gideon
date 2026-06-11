package main

import "fmt"

func Count(s string) map[rune]int {
	count := make(map[rune]int)

	for _, r := range s {
		count[r]++
	}
	for con, ind := range count {
		fmt.Println(string(con), ind)
	}

}

func main() {
	name := map[string]int{
		"Gideon": 25,
		"John":   30,
		"Mary":   18,
	}
	fmt.Println(name["Gideon"])

	ages := map[string]int{
		"Gideon": 25,
		"John":   30,
		"Mary":   18,
	}
	fmt.Println(ages)

	prices := map[string]int{
		"apple":  100,
		"banana": 300,
	}
	fmt.Println(prices)

	students := map[string]int{
		"Gideon": 90,
		"John":   80,
		"Mary":   95,
	}

	delete(students, "John")
	fmt.Println(students)

	result := Count("hello")
	fmt.Println(result)

}
