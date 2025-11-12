package main

import (
	"app/data"
	"html/template"
	"log"
	"net/http"
	"sync"
)

var (
	htmxNotes = data.HTMXKnowledge
	mu        sync.Mutex
)

func main() {
	tmpl := template.Must(template.ParseFiles("templates/index.html"))

	// Servir les fichiers statiques
	fs := http.FileServer(http.Dir("public"))
	http.Handle("/public/", http.StripPrefix("/public/", fs))

	// Page principale
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		viewData := map[string]any{
			"Title":         "HTMX Essentials",
			"Intro":         "HTMX is a JavaScript library that you use without writing JavaScript code.",
			"HTMXKnowledge": htmxNotes,
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := tmpl.ExecuteTemplate(w, "index.html", viewData); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})

	// Soumission HTMX
	http.HandleFunc("/note", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		note := r.FormValue("note")
		if note == "" {
			http.Error(w, "Empty note", http.StatusBadRequest)
			return
		}

		// Ajouter la note au début de la liste
		mu.Lock()
		htmxNotes = append([]string{note}, htmxNotes...)
		mu.Unlock()

		// Rediriger sur la page principale
		http.Redirect(w, r, "/", http.StatusSeeOther)
	})

	log.Println("Server running on http://localhost:3000")
	log.Fatal(http.ListenAndServe(":3000", nil))
}
