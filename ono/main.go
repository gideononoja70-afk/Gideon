package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
)

func main() {
	var err error
	tem, err = template.ParseFiles("template/index.html")
	if err != nil {
		log.Fatal(err)
	}

	http.Handle("/", http.FileServer(http.Dir("./template")))
	http.HandleFunc("/ascii-art", ascii)
	http.HandleFunc("/ascii-art-switch", handleswitch)
	fmt.Println("http://localhost:8080/ascii-art")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
