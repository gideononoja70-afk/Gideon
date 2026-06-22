package main

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

func handle(w http.ResponseWriter, r *http.Request) {
	mode := r.URL.Query().Get("mode")
	name := r.URL.Query().Get("name")
	age := r.URL.Query().Get("age")

	if name == "" {
		fmt.Fprintln(w, strings.ToUpper(mode), strings.ToUpper("failed"))
		fmt.Fprintln(w, "name is missing")
		return
	}

	nit, _ := strconv.Atoi(age)
	if nit < 18 {
		fmt.Fprintln(w, "Acess Denied")
	}

	fmt.Fprintln(w, strings.ToUpper(mode), strings.ToUpper("mode"))

	fmt.Fprintln(w, "Welcome", name)

}
func main() {
	http.HandleFunc("/app", handle)

	fmt.Println("server http://localhost:8080")

	http.ListenAndServe(":8080", nil)

}
