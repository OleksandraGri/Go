package main

import (
	"html/template"
	"net/http"
	"path/filepath"
)

func renderTemplate(w http.ResponseWriter, tmpl string, data interface{}) {
	files := []string{
		filepath.Join("templates", "layout.html"),
		filepath.Join("templates", tmpl+".html"),
	}

	ts, err := template.ParseFiles(files...)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	err = ts.ExecuteTemplate(w, "layout", data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func main() {
	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		renderTemplate(w, "index", "Головна - Житомир")
	})
	http.HandleFunc("/history", func(w http.ResponseWriter, r *http.Request) {
		renderTemplate(w, "history", "Історія міста")
	})
	http.HandleFunc("/places", func(w http.ResponseWriter, r *http.Request) {
		renderTemplate(w, "places", "Визначні місця")
	})
	http.HandleFunc("/about", func(w http.ResponseWriter, r *http.Request) {
		renderTemplate(w, "about", "Про нас")
	})
	http.HandleFunc("/contacts", func(w http.ResponseWriter, r *http.Request) {
		renderTemplate(w, "contacts", "Контакти")
	})

	println("Сервер запущено: http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
