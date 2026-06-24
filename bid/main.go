package main

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
)

func ping(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "pong")

}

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

func hello(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if r.Method != "GET" {
		http.Error(w, "Method Error", http.StatusMethodNotAllowed)
		return
	}

	if name != "" {
		fmt.Fprintln(w, "Hello,", name+"!")

	} else {
		fmt.Fprintln(w, "Hello, Guest!")
	}

}

func count(w http.ResponseWriter, r *http.Request) {

	if r.Method == "GET" {
		fmt.Fprintln(w, "Send a POST request with text to count words")

	}

	if r.Method == "POST" {

		data, _ := io.ReadAll(r.Body)

		fmt.Fprintln(w, len(data))

	}

}

func calculate(w http.ResponseWriter, r *http.Request) {

	op := r.URL.Query().Get("op")

	a := r.URL.Query().Get("a")
	b := r.URL.Query().Get("b")

	tip := false

	if op == "add" {
		nit, _ := strconv.Atoi(a)
		num, _ := strconv.Atoi(b)
		fmt.Fprintln(w, nit+num)
		tip = true

	}

	if !tip {
		http.Error(w, "operation is unknown or parsing fails", 400)
		return
	}

}

func agent(w http.ResponseWriter, r *http.Request) {
	name := r.Header.Get("User-Agent")

	if name == "" {
		http.Error(w, "Error", 400)
	}
	fmt.Fprintln(w, "You are visiting us using:", name)
}

func dashboard(w http.ResponseWriter, r *http.Request) {
	nin := r.Header.Get("X-API-Key")

	if nin != "secret123" {
		http.Error(w, "Not the passcpde", http.StatusUnauthorized)
	}

}

func legacy(w http.ResponseWriter, r *http.Request) {

	http.Redirect(w, r, "/v2", http.StatusMovedPermanently)

}

func v2(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Welcome to version 2")
}

func main() {
	http.HandleFunc("/status", status)
	http.HandleFunc("/headers", headers)
	http.HandleFunc("/echo", echo)
	http.HandleFunc("/hello", hello)
	http.HandleFunc("/count", count)
	http.HandleFunc(" /method-inspector", ment)
	http.HandleFunc("/agent", agent)
	http.HandleFunc("/calculate", calculate)
	http.HandleFunc("/dashboard", dashboard)
	http.HandleFunc("/legacy", legacy)
	http.HandleFunc("/v2", v2)
	http.HandleFunc("/ping", ping)

	fmt.Println("http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
