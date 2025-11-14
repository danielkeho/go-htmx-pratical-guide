package main

import (
	"html/template"
	"log"
	"net/http"
	"strconv"
	"sync"
	"time"
)

// Goal structure
type Goal struct {
	ID   string
	Text string
}

// Global slice and mutex for concurrency safety
var (
	courseGoals []Goal
	mu          sync.Mutex
)

// Template cache
var tmpl = template.Must(template.ParseGlob("templates/*.html"))

func main() {
	// Serve static assets
	fs := http.FileServer(http.Dir("public"))
	http.Handle("/public/", http.StripPrefix("/public/", fs))

	// Home page
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		mu.Lock()
		defer mu.Unlock()
		if err := tmpl.ExecuteTemplate(w, "index.html", courseGoals); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})

	// Add a new goal (hx-post)
	http.HandleFunc("/goals", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Invalid method", http.StatusMethodNotAllowed)
			return
		}

		if err := r.ParseForm(); err != nil {
			http.Error(w, "Invalid form", http.StatusBadRequest)
			return
		}

		text := r.FormValue("goal")
		if text == "" {
			http.Error(w, "Empty goal", http.StatusBadRequest)
			return
		}

		mu.Lock()
		defer mu.Unlock()
		id := strconv.FormatInt(time.Now().UnixNano(), 10)
		newGoal := Goal{ID: id, Text: text}
		courseGoals = append(courseGoals, newGoal)

		time.Sleep(1 * time.Second)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := tmpl.ExecuteTemplate(w, "goal.html", newGoal); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})

	// Delete a goal (hx-delete)
	http.HandleFunc("/goals/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			http.Error(w, "Invalid method", http.StatusMethodNotAllowed)
			return
		}

		id := r.URL.Path[len("/goals/"):]
		mu.Lock()
		defer mu.Unlock()

		for i, g := range courseGoals {
			if g.ID == id {
				courseGoals = append(courseGoals[:i], courseGoals[i+1:]...)
				break
			}
		}

		w.WriteHeader(http.StatusOK)
	})

	// Run server
	log.Println("Server running on http://localhost:3000")
	log.Fatal(http.ListenAndServe(":3000", nil))
}
