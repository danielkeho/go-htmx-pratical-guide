package components

import (
	"app/data"
	"fmt"
)

// RenderLocation rend un élément HTML <li> représentant un lieu.
// Si isAvailableLocation est true → bouton "ajouter" (hx-post)
// Sinon → bouton "supprimer" (hx-delete)
func RenderLocation(location data.Location, isAvailableLocation bool) string {
	var attributes string

	if isAvailableLocation {
		// Bouton pour ajouter le lieu à la liste "intéressante"
		attributes = fmt.Sprintf(`
			hx-post="/places"
			hx-vals='{"locationId": "%s"}'
			hx-target="#interesting-locations"
			hx-swap="beforeend show:#int-locations-section:top"
			data-action="add"
		`, location.ID)
	} else {
		// Bouton pour supprimer le lieu de la liste
		attributes = fmt.Sprintf(`
			hx-delete="/places/%s" 
			hx-target="closest li"
			hx-swap="outerHTML"
			data-action="remove"
		`, location.ID)
	}

	return fmt.Sprintf(`
		<li class="location-item">
			<button %s>
				<img src="/public/images/%s" alt="%s" />
				<h3>%s</h3>
			</button>
		</li>
	`, attributes, location.Image.Src, location.Image.Alt, location.Title)
}
