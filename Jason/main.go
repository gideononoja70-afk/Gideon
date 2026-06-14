package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

type User struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func main() {

	http.Handle("/", http.FileServer(http.Dir("./tem")))

	http.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {

		user := User{
			Name: r.FormValue("name"),

			Email: r.FormValue("email"),
		}

		file, err := os.ReadFile("users.json")
		if err != nil {
			file = []byte("[]")
		}

		var users []User
		json.Unmarshal(file, &users)
		users = append(users, user)

		data, err := json.MarshalIndent(users, "", " ")
		if err != nil {
			fmt.Println("errora", err)
		}

		err = os.WriteFile("users.json", data, 0644)
		if err != nil {
			fmt.Println(err)
		}

		fmt.Println("saved successfuly")
	})
	fmt.Println("server running on http://localhost:8080")
	http.ListenAndServe(":8080", nil)

}
