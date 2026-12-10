package main

// Point de départ du programme : on charge les templates,
// on déclare les routes (les adresses du site) et on lance le serveur.

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
)

const port = "8080"

func main() {
	// ------------------------------------------------------------
	// 1. On charge tous les fichiers HTML du dossier "templates".
	//    Si un fichier a une erreur, on arrête tout de suite le programme.
	// ------------------------------------------------------------
	var err error
	templates, err = template.ParseGlob("templates/*.html")
	if err != nil {
		log.Fatal("Impossible de charger les templates : ", err)
	}

	// ------------------------------------------------------------
	// 2. Les fichiers "statiques" (CSS, images) du dossier "static"
	//    sont accessibles à l'adresse /static/...
	// ------------------------------------------------------------
	fichiers := http.FileServer(http.Dir("static"))
	http.Handle("GET /static/", http.StripPrefix("/static/", fichiers))

	// ------------------------------------------------------------
	// 3. Les routes : "MÉTHODE /adresse"  =>  fonction à appeler
	//    {$} veut dire "exactement /" (sinon "/" attrape tout).
	//    {id} est une partie variable de l'adresse.
	// ------------------------------------------------------------
	http.HandleFunc("GET /{$}", pageAccueil)
	http.HandleFunc("GET /collection", pageCollection)
	http.HandleFunc("GET /categorie/{nom}", pageCategorie)
	http.HandleFunc("GET /entree/{id}", pageDetail)
	http.HandleFunc("GET /recherche", pageRecherche)
	http.HandleFunc("GET /favoris", pageFavoris)
	http.HandleFunc("POST /favoris/ajouter", ajouterFavori)
	http.HandleFunc("POST /favoris/supprimer", supprimerFavori)
	http.HandleFunc("GET /a-propos", pageAPropos)

	// Toutes les autres adresses => page 404
	http.HandleFunc("/", pageIntrouvable)

	// ------------------------------------------------------------
	// 4. On démarre le serveur
	// ------------------------------------------------------------
	fmt.Println("Serveur lancé sur http://localhost:" + port)
	err = http.ListenAndServe(":"+port, nil)
	if err != nil {
		log.Fatal("Le serveur s'est arrêté : ", err)
	}
}
