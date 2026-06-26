package main

import (
	"fmt"
	"net/http"
)

func UserService(w http.ResponseWriter, r *http.Request) {

	if r.Method == http.MethodGet {

		name := r.URL.Query().Get("name")
		age := r.URL.Query().Get("age")
		if name == "" || age == "" {
			http.Error(w, "missing query", http.StatusBadRequest)
		}

		fmt.Fprintln(w, "Hello", name+"!")

		fmt.Fprintln(w, "You are", age+" years old.")

	}

	if r.Method == http.MethodPost {
		username := r.FormValue("username")

		country := r.FormValue("country")

		if username == "" || country == "" {
			http.Error(w, "missing form field", http.StatusBadRequest)
			return
		}

		if country != "Nigeria" {
			http.Error(w, "country not allowed", http.StatusForbidden)
			return

		}
		if username == "Gideon" || country == "Nigeria" {
			fmt.Fprintln(w, "Welcome", username+" from "+country+"!")
			return
		}

	}
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)

	}

}
