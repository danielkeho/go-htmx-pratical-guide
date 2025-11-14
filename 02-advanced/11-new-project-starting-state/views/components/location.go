package components

import (
	"app/data"
	"fmt"
)

func RenderLocation(location data.Location) string {
	return fmt.Sprintf(`
		<li class="location-item">
			<button>
				<img src="/public/images/%s" alt="%s" />
				<h3>%s</h3>
			</button>
		</li>
	`, location.Image.Src, location.Image.Alt, location.Title)
}
