package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Student struct {
	Name string
	Age  int
}

func GetStudent(w http.ResponseWriter, r *http.Request) {

	fmt.Println("Server B: Browser/Server requested student")

	student := Student{
		Name: "Gidy Jay",
		Age:  20,
	}

	fmt.Println("Server B: Before Encode")
	fmt.Println(student)

	err := json.NewEncoder(w).Encode(student)
	if err != nil {
		http.Error(w, "Error", http.StatusInternalServerError)
		return
	}

	fmt.Println("Server B: Student encoded and sent as JSON")
}

func main() {

	http.HandleFunc("/student", GetStudent)

	fmt.Println("Server B running on :9000")

	http.ListenAndServe(":9000", nil)
}