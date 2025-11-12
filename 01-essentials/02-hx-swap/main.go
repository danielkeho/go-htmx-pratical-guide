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

	// -------------------------------------------------------------------------------------
	// Option 1 : Charger le JSON depuis un fichier à l’exécution depuis un chemin relatif
	// -------------------------------------------------------------------------------------
	// Cette approche permet de modifier le fichier JSON sans recompiler.
	/*
		dataBytes, err := os.ReadFile("data/info.json")
		if err != nil {
			log.Fatalf("Cannot read JSON file: %v", err)
		}

		var data []string
		if err := json.Unmarshal(dataBytes, &data); err != nil {
			log.Fatalf("Error parsing JSON: %v", err)
		}
	*/
	// -------------------------------------------------------------
	// Option 2 : Charger les données Go embarquées (data/info.go)
	// -------------------------------------------------------------
	data := data.HTMXKnowledge

	// -------------------------------------------------------------
	// Servir les fichiers statiques (CSS, JS, images, etc.)
	// -------------------------------------------------------------
	fs := http.FileServer(http.Dir("public"))
	http.Handle("/public/", http.StripPrefix("/public/", fs))

	// -------------------------------------------------------------
	// Page principale
	// -------------------------------------------------------------
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		viewData := map[string]any{
			"Title": "HTMX Essentials",
			"Intro": "HTMX is a JavaScript library that you use without writing JavaScript code.",
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := tmpl.Execute(w, viewData); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})

	// -------------------------------------------------------------
	// Fragment HTMX /info
	// -------------------------------------------------------------
	http.HandleFunc("/info", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := tmpl.ExecuteTemplate(w, "info.html", data); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})

	// -------------------------------------------------------------
	// Démarrage du serveur HTTP
	// -------------------------------------------------------------
	log.Println("Server running on http://localhost:3000")
	log.Fatal(http.ListenAndServe(":3000", nil))
}
