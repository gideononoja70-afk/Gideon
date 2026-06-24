package main

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
)

func status(w http.ResponseWriter, r *http.Request) {

	code := r.URL.Query().Get("code")

	if code == "" {
		http.Error(w, "code parameter is required", 400)
		return
	}

	nit, err := strconv.Atoi(code)
	if err != nil {
		http.Error(w, "code must be a valid integer", 400)
		return
	}

	if nit != 100 || nit != 599 {
		http.Error(w, "code must be a valid HTTP status code (100–599)", 404)
		return
	}

}

func headers(w http.ResponseWriter, r *http.Request) {

	name := r.Header.Get("X-Custom-Token")

	if name == "" {
		http.Error(w, "X-Custom-Token header is missing", 400)
	} else {
		fmt.Fprintln(w, "Token received:", name)
	}

}

func echo(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Methd Error", http.StatusMethodNotAllowed)
	}

	data, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Error", 400)
		defer r.Body.Close()
		return
	}

	if len(data) == 0 {
		http.Error(w, "body cannot be empty", 400)
		return

	}
	fmt.Fprintln(w, string(data))

}

func ment(w http.ResponseWriter, r *http.Request) {

	name := false
	if r.Method == "GET" {
		fmt.Fprintln(w, "You made a GET request.")
		name = true

	}

	if r.Method == "POST" {
		fmt.Fprintln(w, "You made a POST request.")
		name = true

	}

	if !name {
		fmt.Fprintln(w, "You made a [METHOD] request.")
	}
}

func main() {
	http.HandleFunc("/status", status)
	http.HandleFunc("/headers", headers)
	http.HandleFunc("/echo", echo)
	http.HandleFunc(" /method-inspector", ment)
	fmt.Println("http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
