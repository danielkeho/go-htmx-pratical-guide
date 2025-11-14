package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"sync"
)

var (
	goals []string
	mu    sync.Mutex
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

		// Génère un fragment HTML sans créer de fichier .html
		index := len(goals) - 1
		htmlFragment := fmt.Sprintf(`
		<li id="goal-%d">
			<span>%s</span>
			<button>Remove</button>
		</li>
	`, index, template.HTMLEscapeString(goal))

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(htmlFragment))

	})

	// Supprimer un objectif
	http.HandleFunc("/goal/remove", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		r.ParseForm()
		indexStr := r.FormValue("index")
		index, err := strconv.Atoi(indexStr)
		if err != nil || index < 0 || index >= len(goals) {
			http.Error(w, "Invalid index", http.StatusBadRequest)
			return
		}

		mu.Lock()
		goals = append(goals[:index], goals[index+1:]...)
		mu.Unlock()

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := tmpl.ExecuteTemplate(w, "goals.html", goals); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})

	log.Println("Server running on http://localhost:3000")
	log.Fatal(http.ListenAndServe(":3000", nil))
}
