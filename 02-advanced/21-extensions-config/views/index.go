package views

import (
	"app/data"
	"app/views/components"
	"fmt"
	"strings"
)

func RenderLocationsPage(suggestedLocations, availableLocations, interestingLocations []data.Location) string {
	// Liste des lieux "suggérés"
	var suggestedItems []string
	for _, loc := range suggestedLocations {
		suggestedItems = append(suggestedItems, components.RenderLocation(loc, true))
	}

	// Liste des lieux "rêvés"
	var interestingItems []string
	for _, loc := range interestingLocations {
		interestingItems = append(interestingItems, components.RenderLocation(loc, false))
	}

	// Liste des lieux "disponibles"
	var availableItems []string
	for _, loc := range availableLocations {
		availableItems = append(availableItems, components.RenderLocation(loc, true))
	}

	// Construction du HTML complet
	return fmt.Sprintf(`<!DOCTYPE html>
    <html>
      <head>
        <title>Interesting Locations</title>
        <link rel="stylesheet" href="/public/main.css" />
        <link rel="icon" href="/public/logo.png" />
        <script src="/public/htmx.js" defer></script>
        <script src="/public/htmx-ext-debug.js" defer></script>
        <script src="/public/main.js" defer></script>
      </head>
      <body hx-ext="debug">
        <header>
          <img src="/public/logo.png" alt="Stylized globe" />
          <h1>PlacePicker</h1>
          <p>
            Create your personal collection of places you would like to visit or
            you have visited.
          </p>
        </header>
        <main>
          <section id="suggested-locations-section">
            <h2>Currently suggested</h2>
            <ul class="locations" id="suggested-locations"
            hx-get="/suggested-locations"
            hx-trigger="every 5s"
            >
            %s
            </ul>
          </section>

          <section  id="int-locations-section"  class="locations-category">
            <h2>My Dream Locations</h2>
            <ul id="interesting-locations" class="locations">
              %s
            </ul>
          </section>

          <section class="locations-category">
            <h2>Available Locations</h2>
            <ul id="available-locations" class="locations">
              %s
            </ul>
          </section>
        </main>
      </body>
    </html>`,
		strings.Join(suggestedItems, ""),
		strings.Join(interestingItems, ""),
		strings.Join(availableItems, ""),
	)
}
