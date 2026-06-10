package main

import "fmt"

func main() {

	var name []string
	name = append(name, "gideon")
	name = append(name, "john")
	name = append(name, "mary")
	fmt.Println(name)

	words := []string{
		"go",
		"programming",
		"web",
		"backend",
		"api",
	}

	var nit []string

	for _, r := range words {

		if len(r) > 3 {
			nit = append(nit, r)
		}

	}
	fmt.Println(nit)

	a := []string{"A", "B"}
	b := []string{"C", "D"}

	a = append(a, b...)

	fmt.Println(a)

}
