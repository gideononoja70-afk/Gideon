package main

import (
	"fmt"
	"net/http"
	"text/template"
)

type erri struct {
	Error string
	Run   string
}

func main() {

	http.Handle("/", http.FileServer(http.Dir("./template")))
	tem := template.Must(template.ParseFiles("template/in.html"))

	http.HandleFunc("/ascii", func(w http.ResponseWriter, r *http.Request) {

		nin := erri{}

		if r.Method == "POST" {
			nit := false

			name := r.FormValue("name")

			if name == "" {
				nin.Error = "cant be empty"
				nit = true
			}

			if !nit {
				nin.Run = "SuccessFul"

			}
		}
		tem.Execute(w, nin)

	})
	fmt.Println("server running on http://localhost:8080/ascii")
	http.ListenAndServe(":8080", nil)

}
