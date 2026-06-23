package main

import (
	"fmt"
	"net/http"
	"strings"
	"text/template"
)

var result []string

func main() {

	temp := template.Must(template.ParseFiles("submit.html"))
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.Error(w, "Route Not Found", 404)
			return
		}

		if r.Method == http.MethodPost {

			text := strings.TrimSpace(r.FormValue("feedback"))

			result = append(result, text)
			if text == "" {
				http.Error(w, "cant be empty", 400)
				return
			}

			http.Redirect(w, r, "/submit", http.StatusSeeOther)
			return
		}

		http.ServeFile(w, r, "index.html")

	})

	http.HandleFunc("/submit", func(w http.ResponseWriter, r *http.Request) {
		temp.Execute(w, result)

	})
	fmt.Println("http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
