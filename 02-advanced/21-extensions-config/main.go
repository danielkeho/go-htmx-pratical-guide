package main

import (
	"app/data"
	"app/views"
	"app/views/components"
	"fmt"
	"math/rand"
	"net/http"
	"strings"
	"time"
)

// Tableau des lieux ajoutés par l'utilisateur
var interestingLocations []data.Location

func main() {
	// Gestion des fichiers statiques (CSS, images, JS...)
	fs := http.FileServer(http.Dir("public"))
	http.Handle("/public/", http.StripPrefix("/public/", fs))

	// Page d'accueil
	http.HandleFunc("/", handleHome)

	// Ajouter un lieu à la liste "intéressante"
	http.HandleFunc("/places", handleAddPlace)

	// Supprimer un lieu
	http.HandleFunc("/places/", handleDeletePlace)

	// Supprimer un lieu
	http.HandleFunc("/suggested-locations", handleSuggestedLocations)

	fmt.Println("Serveur démarré sur http://localhost:3000")
	http.ListenAndServe(":3000", nil)
}

// -----------------------------------------------------------
// Handler pour la page d'accueil
// -----------------------------------------------------------
func handleHome(w http.ResponseWriter, r *http.Request) {
	// On filtre les lieux disponibles pour exclure ceux déjà dans la liste intéressante
	var availableLocations []data.Location
	for _, loc := range data.AVAILABLE_LOCATIONS {
		if !contains(interestingLocations, loc) {
			availableLocations = append(availableLocations, loc)
		}
	}

	// Rendu HTML complet
	page := views.RenderLocationsPage(getSuggestedLocations(), availableLocations, interestingLocations)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(page))
}

// -----------------------------------------------------------
// Handler pour ajouter un lieu à la liste intéressante
// -----------------------------------------------------------
func handleAddPlace(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}

	locationId := r.FormValue("locationId")
	var selected *data.Location

	// Recherche du lieu correspondant dans la liste des lieux disponibles
	for _, loc := range data.AVAILABLE_LOCATIONS {
		if loc.ID == locationId {
			selected = &loc
			break
		}
	}

	if selected == nil {
		http.Error(w, "Lieu introuvable", http.StatusNotFound)
		return
	}

	interestingLocations = append(interestingLocations, *selected)

	var availableLocations []data.Location
	for _, loc := range data.AVAILABLE_LOCATIONS {
		if !contains(interestingLocations, loc) {
			availableLocations = append(availableLocations, loc)
		}
	}

	var availableItems []string
	for _, loc := range availableLocations {
		availableItems = append(availableItems, components.RenderLocation(loc, true))
	}

	// Pour simplifier : retour d'un message texte temporaire (TODO à remplacer par HTMX plus tard)
	fragment := components.RenderLocation(*selected, false)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(fmt.Sprintf(`%s<ul id="available-locations" class="locations" hx-swap-oob="true">
     %s
    </ul>`, fragment, strings.Join(availableItems, ""))))
}

// -----------------------------------------------------------
// Handler pour supprimer un lieu de la liste intéressante
// -----------------------------------------------------------
func handleDeletePlace(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}

	// Récupération de l’ID depuis l’URL (ex: /places/123)
	id := strings.TrimPrefix(r.URL.Path, "/places/")

	index := -1
	for i, loc := range interestingLocations {
		if loc.ID == id {
			index = i
			break
		}
	}

	if index == -1 {
		http.Error(w, "Lieu introuvable", http.StatusNotFound)
		return
	}

	// Suppression du lieu du tableau
	interestingLocations = append(interestingLocations[:index], interestingLocations[index+1:]...)

	var availableLocations []data.Location
	for _, loc := range data.AVAILABLE_LOCATIONS {
		if !contains(interestingLocations, loc) {
			availableLocations = append(availableLocations, loc)
		}
	}

	var availableItems []string
	for _, loc := range availableLocations {
		availableItems = append(availableItems, components.RenderLocation(loc, true))
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(fmt.Sprintf(`<ul id="available-locations" class="locations" hx-swap-oob="true">
     %s
    </ul>`, strings.Join(availableItems, ""))))
}

// -----------------------------------------------------------
// Fonction utilitaire : vérifie si un lieu est déjà dans la liste
// -----------------------------------------------------------
func contains(list []data.Location, loc data.Location) bool {
	for _, l := range list {
		if l.ID == loc.ID {
			return true
		}
	}
	return false
}

// GetSuggestedLocations retourne 1 ou 2 lieux aléatoires parmi ceux
// qui ne figurent pas déjà dans la liste des lieux intéressants.
func getSuggestedLocations() []data.Location {
	// Création d'une map pour identifier rapidement les lieux déjà sélectionnés
	interestingMap := make(map[string]bool)
	for _, loc := range interestingLocations {
		interestingMap[loc.ID] = true
	}

	// Filtrage des lieux disponibles (exclut les lieux déjà intéressants)
	var filtered []data.Location
	for _, loc := range data.AVAILABLE_LOCATIONS {
		if !interestingMap[loc.ID] {
			filtered = append(filtered, loc)
		}
	}

	// Cas où il y a moins de 2 lieux disponibles
	if len(filtered) <= 2 {
		return filtered
	}

	// Initialisation du générateur aléatoire
	rand.Seed(time.Now().UnixNano())

	// Sélection du premier lieu aléatoire
	index1 := rand.Intn(len(filtered))
	suggested1 := filtered[index1]
	filtered = append(filtered[:index1], filtered[index1+1:]...)

	// Sélection du second lieu aléatoire
	index2 := rand.Intn(len(filtered))
	suggested2 := filtered[index2]

	return []data.Location{suggested1, suggested2}
}

func handleSuggestedLocations(w http.ResponseWriter, r *http.Request) {
	// Récupère les lieux suggérés (filtrés + aléatoires)
	suggested := getSuggestedLocations()

	// Construit le HTML en concaténant les rendus
	var rendered []string
	for _, loc := range suggested {
		rendered = append(rendered, components.RenderLocation(loc, true))
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(strings.Join(rendered, "")))
}
