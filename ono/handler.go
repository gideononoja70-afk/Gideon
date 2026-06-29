package main

import (
	"html/template"
	"net/http"
	"strings"
)

type User struct {
	Text   string
	Banner string
	Result string
}

var tem *template.Template

func ascii(w http.ResponseWriter, r *http.Request) {

	if r.Method == http.MethodGet {
		err := tem.Execute(w, nil)
		if err != nil {
			http.Error(w, "Internal Server Error", 500)
		}
		return
	}
	if r.Method == "POST" {
		text := r.FormValue("text")
		banner := r.FormValue("banner")
		if banner == "" {
			http.Error(w, "banner Empty", 404)
			return

		}

		if text == "" {
			http.Error(w, "Field is Empty", 500)
			return
		}

		text = strings.ReplaceAll(text, "\r\n", "\n")

		for _, r := range text {
			if r == '\n' {
				continue
			}
		}

		switch banner {
		case "standard":
			banner = "standard.txt"
		case "shadow":
			banner = "shadow.txt"
		case "thinkertoy":
			banner = "thinkertoy.txt"
		default:
			http.Error(w, "Invalid banner", http.StatusBadRequest)
			return
		}

		data, err := LoadBanner(banner)
		if err != nil {
			http.Error(w, "internal Error", 500)
		}

		if len(data) == 1 {
			http.Error(w, "empty banner oh", http.StatusInternalServerError)
			return

		}

		st := User{
			Text:   text,
			Banner: banner,
			Result: Generate(text, data),
		}
		tem.Execute(w, st)

	}

}

func handleswitch(w http.ResponseWriter, r *http.Request) {
	text := r.URL.Query().Get("text")
	banner := r.URL.Query().Get("banner")
	data, err := LoadBanner(banner)
	if err != nil {
		http.Error(w, "internal Error", 500)
	}

	st := User{
		Text:   text,
		Banner: banner,
		Result: Generate(text, data),
	}
	tem.Execute(w, st)

}
