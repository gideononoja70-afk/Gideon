package main

import (
	"fmt"
	"html/template"
	"net/http"
)

type User struct {
	Name   string
	Age    string
	Course string
}

func Home(w http.ResponseWriter, r *http.Request) {

	if r.Method == http.MethodGet {

		http.ServeFile(w, r, "template/home.html")
	}
	if r.Method != http.MethodGet {
		http.Error(w, "error", http.StatusMethodNotAllowed)
		return
	}
}

func Register(w http.ResponseWriter, r *http.Request) {

	tem, err := template.ParseFiles("template/sucess.html")
	if err != nil {
		http.Error(w, "error", 400)
	}
	if r.Method == http.MethodGet {

		http.ServeFile(w, r, "template/register.html")
	}
	name := r.FormValue("name")
	age := r.FormValue("age")
	course := r.FormValue("course")
	if r.Method == http.MethodPost {
		if name == "" || age == "" || course == "" {
			http.Error(w, "All fields are required", 400)
			return

		}

	}
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		http.Error(w, "error", http.StatusMethodNotAllowed)
		return
	}

	nit := User{
		Name:   name,
		Age:    age,
		Course: course,
	}

	tem.Execute(w, nit)

}

func main() {

	http.HandleFunc("/", Home)
	http.HandleFunc("/register", Register)
	fmt.Println("http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
