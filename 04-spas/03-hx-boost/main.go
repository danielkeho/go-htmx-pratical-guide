package main

import (
	"app/products"
	"fmt"
	"html/template"
	"log"
	"net/http"
)

func main() {

	// Servir statiques depuis /public
	fs := http.FileServer(http.Dir("public"))
	http.Handle("/public/", http.StripPrefix("/public/", fs))

	// Route homepage
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		tpl, err := template.ParseFiles("templates/index.html")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		tpl.Execute(w, products.PRODUCTS)
	})

	// Route produit
	http.HandleFunc("/products/", func(w http.ResponseWriter, r *http.Request) {
		id := r.URL.Path[len("/products/"):]

		var prod *products.Product
		for _, p := range products.PRODUCTS {
			if p.ID == id {
				prod = &p
				break
			}
		}

		if prod == nil {
			http.NotFound(w, r)
			return
		}

		tpl, err := template.ParseFiles("templates/product.html")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		tpl.Execute(w, prod)
	})

	http.HandleFunc("/cart", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
			return
		}

		// TODO: traiter l’ajout au panier ici…

		// Redirection vers /
		http.Redirect(w, r, "/", http.StatusSeeOther)
	})

	fmt.Println("Server running on http://localhost:3000")
	log.Fatal(http.ListenAndServe(":3000", nil))
}
