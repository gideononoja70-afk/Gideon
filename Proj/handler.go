package main

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"text/template"
)

var tmpl *template.Template

func Home(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		tmpl.Execute(w, nil)

	}
	name := r.FormValue("name")
	age := r.FormValue("age")
	course := r.FormValue("course")

	if r.Method == "POST" {

		if name == "" {
			http.Error(w, "cannot be empty", http.StatusBadRequest)
			return
		}

		name = strings.TrimSpace(name)

		if len(name) <= 3 {
			http.Error(w, "Minimum Lenght 3", http.StatusBadRequest)
			return
		}

		if age == "" {
			http.Error(w, "Cannot be empty", http.StatusBadRequest)
			return
		}

		data, err := strconv.Atoi(age)
		if err != nil {
			http.Error(w, "not a number", http.StatusBadRequest)
			return
		}

		if data < 16 || data > 126 {
			http.Error(w, "Under Age", http.StatusBadRequest)
			return
		}

		if course == "" {
			http.Error(w, "Cannot be empty", http.StatusBadRequest)
			return
		}

		course = strings.TrimSpace(course)

		if len(course) <= 2 {
			http.Error(w, "Minimum 2", http.StatusBadRequest)
			return
		}

	}

}

func Success(w http.ResponseWriter, r *http.Request) {

}

func Student(w http.ResponseWriter, r *http.Request) {

}
func init() {
	var err error
	tmpl, err = template.ParseFiles("template/index.html")
	if err != nil {
		log.Fatal(err)
	}
}

func main() {
	tmpl, _ = template.ParseFiles("template/index.html")
	http.HandleFunc("/", Home)

	fmt.Println("http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
