package main

import (
	"html/template"
	"net/http"
	"strings"
)

type User struct {
	Result string
	Text   string
	Banner string
}

var tem *template.Template

func ascii(w http.ResponseWriter, r *http.Request) {

	if r.Method == "POST" {

		text := r.FormValue("text")

		if text == "" {
			http.Error(w, "error", 400)
			return
		}

		text = strings.ReplaceAll(text, "\r\n", "\n")

		for _, r := range text {
			if r == '\n' {
				continue
			}

		}

		banner := r.FormValue("banner")
		data, err := LoadBanner(banner)
		if err != nil {
			http.Error(w, "Error", 400)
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
	user := r.URL.Query().Get("text")
	font := r.URL.Query().Get("banner")

	banner, err := LoadBanner(font)
	if err != nil {
		http.Error(w, "404 not found", 404)
		return
	}

	st := User{
		Text:   user,
		Banner: font,
		Result: Generate(user, banner),
	}

	tem.Execute(w, st)

}
