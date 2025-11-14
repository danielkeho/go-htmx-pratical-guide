package components

import (
	"app/data"
	"fmt"
)

func RenderLocation(location data.Location) string {
	return fmt.Sprintf(`
		<li class="location-item">
			<button
			hx-post="/places" 
			hx-vals='{"locationId": "%s"}'
			hx-target="#interesting-locations"
			hx-swap="beforeend">
			<img src="/public/images/%s" alt="%s" />
				<h3>%s</h3>
			</button>
		</li>
	`, location.ID, location.Image.Src, location.Image.Alt, location.Title)
}
