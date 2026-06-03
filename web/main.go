package main

import (
	"fmt"
	"html/template"
	"net/http"
)

func name(s string) string {

	if len(s) != 11 {
		return "out of range"
	}

	if s[0] == '0' {
		s = s[1:]

	}

	s = "+234-" + s[:4] + "-" + s[4:8] + "-" + s[len(s)-4:]
	return s

}

type user struct {
	Name     string
	Phone    string
	Email    string
	Password string
}

func main() {
	tmpl, err := template.ParseFiles("result.html")
	if err != nil {
		fmt.Println(err)
		return
	}

	http.Handle("/", http.FileServer(http.Dir("./")))
	http.HandleFunc("/ascii", func(w http.ResponseWriter, r *http.Request) {

		use := user{
			Name:     r.FormValue("user"),
			Phone:    r.FormValue("phone"),
			Email:    r.FormValue("email"),
			Password: r.FormValue("pass"),
		}

		err := tmpl.Execute(w, use)
		if err != nil {
			http.Error(w, "Template Error", http.StatusInternalServerError)
			return
		}

	})

	http.HandleFunc("/gidy", func(w http.ResponseWriter, r *http.Request) {
		e := r.FormValue("banner")
		fmt.Fprintln(w, "Hi", e)

	})

	fmt.Println("server running on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
