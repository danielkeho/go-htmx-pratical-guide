package main

import (
	"html/template"
	"log"
	"net/http"
)

var (
	goals []string
)

func main() {
	tmpl := template.Must(template.ParseFiles("templates/index.html"))

	// Servir fichiers statiques
	fs := http.FileServer(http.Dir("public"))
	http.Handle("/public/", http.StripPrefix("/public/", fs))

	// Page principale
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		data := map[string]any{"Goals": goals}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := tmpl.ExecuteTemplate(w, "index.html", data); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})

	// Ajouter un objectif
	http.HandleFunc("/goal", func(w http.ResponseWriter, r *http.Request) {

	})

	log.Println("Server running on http://localhost:3000")
	log.Fatal(http.ListenAndServe(":3000", nil))
}
