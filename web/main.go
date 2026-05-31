package main

import (
	"fmt"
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

func main() {
	http.Handle("/", http.FileServer(http.Dir("./")))
	http.HandleFunc("/ascii", func(w http.ResponseWriter, r *http.Request) {
		a := r.FormValue("user")
		b := r.FormValue("phone")
		c := r.FormValue("email")
		d := r.FormValue("pass")

		fmt.Fprintln(w, "your Name is: ", a)
		fmt.Fprintln(w, "your phone Number is: ", name(b))
		fmt.Fprintln(w, "your Email is: ", c)
		fmt.Fprintln(w, "your Password is: ", d)

	})

	http.HandleFunc("/gidy", func(w http.ResponseWriter, r *http.Request) {
		e := r.FormValue("banner")
		fmt.Fprintln(w, "Hi", e)

	})

	fmt.Println("server running on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
