package main

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

func handle(w http.ResponseWriter, r *http.Request) {
	mode := r.URL.Query().Get("mode")
	if mode == "" {
		fmt.Fprintln(w, "NO MODE PROVIDED")
		return
	}

	cm := strings.ToUpper(mode) + " " + strings.ToUpper("failed")
	tv := strings.ToUpper(mode) + " " + strings.ToUpper("mode")
	if mode == "login" {

		name := r.URL.Query().Get("name")
		if name == "" {
			fmt.Fprintln(w, cm)

			fmt.Fprintln(w, "name missing")
			return

		}

		fmt.Fprintln(w, tv)
		fmt.Fprintln(w, "Welcome", name)
	}

	if mode == "check" {
		age := r.URL.Query().Get("age")
		nit, _ := strconv.Atoi(age)
		if nit < 18 {
			fmt.Fprintln(w, tv)
			fmt.Fprintln(w, "Acess Denied")

			return
		} else {
			fmt.Fprintln(w, tv)
			fmt.Fprintln(w, "Access granted")
		}

	}

	fmt.Fprintln(w, "INVALID MODE")

}

func main() {
	http.HandleFunc("/app", handle)

	fmt.Println("server http://localhost:8080")

	http.ListenAndServe(":8080", nil)

}
