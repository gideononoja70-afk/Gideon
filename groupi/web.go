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

func Home(w http.ResponseWriter, r *http.Request) {

	fmt.Println("Server A: Browser visited localhost:8080")

	resp, err := http.Get("http://localhost:9000/student")
	if err != nil {
		http.Error(w, "Cannot contact API", http.StatusInternalServerError)
		return
	}

	defer resp.Body.Close()

	fmt.Println("Server A: Received JSON from Server B")

	var student Student

	err = json.NewDecoder(resp.Body).Decode(&student)
	if err != nil {
		http.Error(w, "Decode Error", http.StatusInternalServerError)
		return
	}

	fmt.Println("Server A: After Decode")
	fmt.Println(student)

	fmt.Fprintf(w, `
	<h1>Student Information</h1>

	<p>Name: %s</p>

	<p>Age: %d</p>
	`, student.Name, student.Age)
}

func main() {

	http.HandleFunc("/", Home)

	fmt.Println("http://localhost:8080/")

	http.ListenAndServe(":8080", nil)
}