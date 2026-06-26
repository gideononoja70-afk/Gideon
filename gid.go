package main

import (
	"fmt"
	"net/http"
)

func UserService(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {

		name := r.URL.Query().Get("name")
		age := r.URL.Query().Get("age")

		if name != "" {
			fmt.Fprintln(w, "Hello", name+"!")
		} else {
			http.Error(w, "missing query", http.StatusBadRequest)
			return

		}

		if age != "" {
			fmt.Fprintln(w, "You are", age+" years old.")
		} else {
			http.Error(w, "missing query", http.StatusBadRequest)
			return

		}

	}

}
