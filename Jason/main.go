package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type User struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Phone string `json:"phone"`
}

func main() {

	user := []User{

		{
			Name:  "Gideon Onoja",
			Email: "gideononoja70@gmail.com",
			Phone: "08149427453",
		},

		{
			Name:  "John",
			Email: "John@gmail.com",
			Phone: "0908763455",
		},
	}

	data, err := json.MarshalIndent(user, "", " ")
	if err != nil {
		fmt.Println("errora", err)
	}

	err = os.WriteFile("users.Json", data, 0644)

	fmt.Println("saved successfuly")

}
