package main

import (
	"fmt"
	"net/http"
)

func main() {
	http.Handle("/", http.FileServer(http.Dir("./")))
	http.HandleFunc("/ascii", func(w http.ResponseWriter, r *http.Request) {
		a := r.FormValue("user")
		b := r.FormValue("phone")
		c := r.FormValue("email")
		d := r.FormValue("pass")

		fmt.Fprintln(w, "your Name is: ", a)
		fmt.Fprintln(w, "your phone Number is: ", b)
		fmt.Fprintln(w, "your Email is: ", c)
		fmt.Fprintln(w, "your Password is: ", d)
	})

	fmt.Println("server running on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
