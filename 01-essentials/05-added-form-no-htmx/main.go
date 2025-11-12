package main

import (
	"app/data"
	"html/template"
	"log"
	"net/http"
)

func main() {
	// Charger le template
	tmpl := template.Must(template.ParseFiles("templates/index.html"))

	// Servir les fichiers statiques
	fs := http.FileServer(http.Dir("public"))
	http.Handle("/public/", http.StripPrefix("/public/", fs))

	// Route principale
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		viewData := map[string]any{
			"Title":         "HTMX Essentials",
			"Intro":         "HTMX is a JavaScript library that you use without writing JavaScript code.",
			"HTMXKnowledge": data.HTMXKnowledge,
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := tmpl.Execute(w, viewData); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})

	log.Println("Server running on http://localhost:3000")
	log.Fatal(http.ListenAndServe(":3000", nil))
}
