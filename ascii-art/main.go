package main

import (
	"fmt"
	"net/http"
	"text/template"
)

type erri struct {
	Error  string
	Run    string
	Result string
}

var result string

func main() {

	http.Handle("/", http.FileServer(http.Dir("./template")))
	tem := template.Must(template.ParseFiles("template/in.html", "template/result.html"))

	http.HandleFunc("/ascii", func(w http.ResponseWriter, r *http.Request) {

		nin := erri{}

		if r.Method == "POST" {
			nit := false

			name := r.FormValue("ban")

			if name == "" {
				nin.Error = "cant be empty"
				nit = true
			}

			if !nit {
				nin.Run = "SuccessFul"

			}
			banner := r.FormValue("banner")

			data, err := LoadBanner(banner)
			if err != nil {
				nin.Error = "could not load banner"
			} else {
				result = Generate(name, data)
			}
			http.Redirect(w, r, "/result", http.StatusSeeOther)
			return
		}
		tem.Execute(w, nin)

	})

	http.HandleFunc("/result", func(w http.ResponseWriter, r *http.Request) {
		data := erri{
			Result: result,
		}

		tem.ExecuteTemplate(w, "result.html", data)

	})
	fmt.Println("server running on http://localhost:8080/ascii")
	http.ListenAndServe(":8080", nil)

}
