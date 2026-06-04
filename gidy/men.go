package main

import (
	"fmt"
	"html/template"
	"net/http"
	"unicode"
)

type neat struct {
	Error string
	Err   string
	Suc   string
}

func main() {
	tem := template.Must(template.ParseFiles("no.html"))

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		mim := neat{}
		if r.Method == "POST" {
			post := false

			name := r.FormValue("name")
			email := r.FormValue("email")

			if name == "" {
				mim.Error = "Cant Be Empty"
				post = true
			}

			for _, r := range email {
				if !unicode.IsLetter(r) {
					mim.Err = "has to be letter"
					post = true

				}
			}

			if !post {
				mim.Suc = "SuccessFul"

			}

		}

		tem.Execute(w, mim)

	})
	fmt.Println("server running on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
