package main

import (
	"html/template"
	"log"
	"math/rand/v2"
	"net/http"
	"strings"
)

// Template global
var templates *template.Template

func main() {
	// Chargement de tous les fichiers HTML du dossier templates/
	templates = template.Must(template.ParseGlob("templates/*.html"))

	// Servir les fichiers statiques depuis /public
	fs := http.FileServer(http.Dir("public"))
	http.Handle("/public/", http.StripPrefix("/public", fs))
	http.Handle("/images/", http.StripPrefix("/images", fs))

	// Routes
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/validate", validateHandler)
	http.HandleFunc("/login", loginHandler)
	http.HandleFunc("/authenticated", authenticatedHandler)

	log.Println("Serveur Go démarré : http://localhost:3000")
	log.Fatal(http.ListenAndServe(":3000", nil))
}

// ------------------------------------------------------
// GET /
// ------------------------------------------------------
func homeHandler(w http.ResponseWriter, r *http.Request) {
	err := templates.ExecuteTemplate(w, "index.html", nil)
	if err != nil {
		http.Error(w, err.Error(), 500)
	}
}

// ------------------------------------------------------
// POST /validate
// ------------------------------------------------------
func validateHandler(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()

	email := r.FormValue("email")
	password := r.FormValue("password")

	if email != "" {
		if !strings.Contains(email, "@") {
			w.Write([]byte("E-Mail address is invalid."))
			return
		}
		return
	}

	if password != "" {
		if len(strings.TrimSpace(password)) < 8 {
			w.Write([]byte("Password must be at least 8 characters long."))
			return
		}
		return
	}
}

// ------------------------------------------------------
// POST /login
// ------------------------------------------------------
func loginHandler(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()

	email := r.FormValue("email")
	password := r.FormValue("password")

	errors := map[string]string{}

	if !strings.Contains(email, "@") {
		errors["email"] = "Please enter a valid email address."
	}

	if len(strings.TrimSpace(password)) < 8 {
		errors["password"] = "Password must be at least 8 characters long."
	}

	// S'il y a des erreurs, on renvoie un fragment HTML
	// errors est supposé être map[string]string
	if len(errors) > 0 {
		w.WriteHeader(http.StatusUnprocessableEntity) // 422

		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		// construire le HTML des erreurs
		var b strings.Builder
		b.WriteString(`<ul id="form-errors">`)
		for _, msg := range errors {
			b.WriteString("<li>")
			b.WriteString(msg)
			b.WriteString("</li>")
		}
		b.WriteString("</ul>")

		w.Write([]byte(b.String()))
		return
	}

	// équivalent de Math.random() > 0 (toujours vrai logiquement)
	if rand.Float64() > 0 {
		w.WriteHeader(http.StatusInternalServerError) // 500
		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		w.Write([]byte(`<p class="error">A server-side error occurred. Please try again.</p>`))
		return
	}

	w.Header().Set("HX-Redirect", "/authenticated")
	w.WriteHeader(http.StatusOK)

}

// ------------------------------------------------------
// GET /authenticated
// ------------------------------------------------------
func authenticatedHandler(w http.ResponseWriter, r *http.Request) {
	err := templates.ExecuteTemplate(w, "authenticated.html", nil)
	if err != nil {
		http.Error(w, err.Error(), 500)
	}
}
