package main

import (
	"app/data"
	"html/template"
	"log"
	"net/http"
)

func main() {
	// Chargement des templates HTML
	tmpl := template.Must(template.ParseGlob("templates/*.html"))

	// Données
	data := data.HTMXKnowledge

	// Servir les fichiers statiques
	fs := http.FileServer(http.Dir("public"))
	http.Handle("/public/", http.StripPrefix("/public/", fs))

	// Page principale
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		viewData := map[string]any{
			"Title": "HTMX Essentials",
			"Intro": "HTMX is a JavaScript library that you use without writing JavaScript code.",
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := tmpl.ExecuteTemplate(w, "index.html", viewData); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})

	// Fragment HTMX /info
	http.HandleFunc("/info", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := tmpl.ExecuteTemplate(w, "info.html", data); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})

	log.Println("Server running on http://localhost:3000")
	log.Fatal(http.ListenAndServe(":3000", nil))
}
