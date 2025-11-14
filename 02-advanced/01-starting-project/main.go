package main

import (
	"html/template"
	"log"
	"net/http"
	"sync"
)

var (
	goals []string
	mu    sync.Mutex
)

func main() {
	tmpl := template.Must(template.ParseFiles("templates/index.html", "templates/goal.html"))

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
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		r.ParseForm()
		goal := r.FormValue("goal")
		if goal == "" {
			http.Error(w, "Empty goal", http.StatusBadRequest)
			return
		}

		mu.Lock()
		goals = append(goals, goal)
		mu.Unlock()

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := tmpl.ExecuteTemplate(w, "goal.html", map[string]any{
			"index": len(goals) - 1,
			"goal":  goal,
		}); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})

	log.Println("Server running on http://localhost:3000")
	log.Fatal(http.ListenAndServe(":3000", nil))
}
