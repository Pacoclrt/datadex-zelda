package main

// Ce fichier contient les outils d'affichage communs à toutes les pages
// et les pages "simples" : accueil, détail d'une entrée, erreurs.

import (
	"bytes"
	"errors"
	"html/template"
	"log"
	"net/http"
	"strconv"
)

// ------------------------------------------------------------
// Les 5 catégories du jeu.
// Code = le nom utilisé par l'API, Nom = ce qu'on affiche en français.
// ------------------------------------------------------------
type Categorie struct {
	Code        string
	Nom         string
	Description string
}

var categories = []Categorie{
	{Code: "creatures", Nom: "Créatures", Description: "Animaux, insectes et poissons d'Hyrule."},
	{Code: "monsters", Nom: "Monstres", Description: "Bokoblins, Lynels, Gardiens et autres dangers."},
	{Code: "materials", Nom: "Matériaux", Description: "Fruits, champignons et ingrédients à cuisiner."},
	{Code: "equipment", Nom: "Équipement", Description: "Épées, arcs, boucliers et flèches."},
	{Code: "treasure", Nom: "Trésors", Description: "Coffres et minerais à récupérer."},
}

// nomCategorie : renvoie le nom français d'une catégorie ("monsters" => "Monstres")
func nomCategorie(code string) string {
	for _, c := range categories {
		if c.Code == code {
			return c.Nom
		}
	}
	return code // si on ne la connaît pas, on garde le code tel quel
}

// ------------------------------------------------------------
// DonneesPage : TOUTES les informations qu'on peut envoyer à un template.
// Chaque page ne remplit que les champs dont elle a besoin,
// les autres restent vides. Une seule structure = plus simple à retenir.
// ------------------------------------------------------------
type DonneesPage struct {
	Titre      string // titre de l'onglet du navigateur
	PageActive string // pour surligner le bon lien dans le menu

	Categories   []Categorie // la liste des 5 catégories
	Entrees      []Entree    // une liste d'entrées (collection, recherche, favoris...)
	Entree       Entree      // une seule entrée (page détail)
	NomCategorie string      // nom français de la catégorie affichée

	// Recherche
	Recherche string

	// Filtres
	Lieux           []string // tous les lieux possibles (pour la liste déroulante)
	FiltreCategorie string
	FiltreLieu      string
	FiltreButin     string

	// Favoris
	EstFavori bool

	// Pagination
	Pagination Pagination

	// Erreurs
	CodeErreur    int
	MessageErreur string
}

// ------------------------------------------------------------
// Les templates HTML, chargés une seule fois au démarrage (dans main.go)
// ------------------------------------------------------------
var templates *template.Template

// ------------------------------------------------------------
// afficher : remplit un template avec les données et l'envoie au navigateur.
// On écrit d'abord dans un "buffer" (une zone de brouillon) :
// si le template plante, on n'envoie pas une page à moitié finie.
// ------------------------------------------------------------
func afficher(w http.ResponseWriter, nomTemplate string, donnees DonneesPage) {
	var brouillon bytes.Buffer
	err := templates.ExecuteTemplate(&brouillon, nomTemplate, donnees)
	if err != nil {
		log.Println("Erreur de template :", err)
		http.Error(w, "Erreur interne du serveur", http.StatusInternalServerError)
		return
	}
	brouillon.WriteTo(w)
}

// ------------------------------------------------------------
// afficherErreur : affiche la jolie page d'erreur avec le bon code HTTP.
// ------------------------------------------------------------
func afficherErreur(w http.ResponseWriter, code int, message string) {
	donnees := DonneesPage{
		Titre:         "Erreur " + strconv.Itoa(code),
		CodeErreur:    code,
		MessageErreur: message,
	}

	var brouillon bytes.Buffer
	err := templates.ExecuteTemplate(&brouillon, "erreur.html", donnees)
	if err != nil {
		// Même la page d'erreur plante : on renvoie un simple texte
		http.Error(w, message, code)
		return
	}
	w.WriteHeader(code) // on envoie le code (404, 500, 503...) AVANT la page
	brouillon.WriteTo(w)
}

// ------------------------------------------------------------
// gererErreurAPI : choisit la bonne page d'erreur selon l'erreur de l'API.
// ------------------------------------------------------------
func gererErreurAPI(w http.ResponseWriter, err error) {
	if errors.Is(err, erreurIntrouvable) {
		afficherErreur(w, http.StatusNotFound, "Cette fiche n'existe pas dans le compendium.")
		return
	}
	// Tous les autres cas : l'API est indisponible
	afficherErreur(w, http.StatusServiceUnavailable,
		"L'API Hyrule Compendium ne répond pas pour le moment. Réessaie dans quelques minutes.")
}

// ============================================================
// PAGE D'ACCUEIL  —  GET /
// ============================================================
func pageAccueil(w http.ResponseWriter, r *http.Request) {
	donnees := DonneesPage{
		Titre:      "Accueil",
		PageActive: "accueil",
		Categories: categories,
	}
	afficher(w, "accueil.html", donnees)
}

// ============================================================
// PAGE DÉTAIL D'UNE ENTRÉE  —  GET /entree/{id}
// ============================================================
func pageDetail(w http.ResponseWriter, r *http.Request) {
	// 1. On lit l'ID dans l'adresse (ex : /entree/12 => "12")
	texteID := r.PathValue("id")

	// 2. On le transforme en nombre. Si ce n'est pas un nombre => erreur 400
	id, err := strconv.Atoi(texteID)
	if err != nil || id < 1 {
		afficherErreur(w, http.StatusBadRequest, "L'identifiant \""+texteID+"\" n'est pas un numéro valide.")
		return
	}

	// 3. On demande l'entrée à l'API (endpoint /entry/{id})
	entree, err := recupererEntree(id)
	if err != nil {
		gererErreurAPI(w, err)
		return
	}

	// 4. On affiche la page
	donnees := DonneesPage{
		Titre:        entree.Nom,
		PageActive:   "collection",
		Entree:       entree,
		NomCategorie: nomCategorie(entree.Categorie),
		EstFavori:    estFavori(entree.ID),
	}
	afficher(w, "detail.html", donnees)
}

// ============================================================
// PAGE D'UNE CATÉGORIE  —  GET /categorie/{nom}
// Utilise l'endpoint /category/{nom} de l'API.
// ============================================================
func pageCategorie(w http.ResponseWriter, r *http.Request) {
	// 1. On lit le nom de la catégorie dans l'adresse (ex : "monsters")
	code := r.PathValue("nom")

	// 2. On vérifie que c'est une des 5 catégories connues
	trouvee := false
	for _, c := range categories {
		if c.Code == code {
			trouvee = true
		}
	}
	if !trouvee {
		afficherErreur(w, http.StatusNotFound, "La catégorie \""+code+"\" n'existe pas.")
		return
	}

	// 3. On demande les entrées de cette catégorie à l'API
	entrees, err := recupererCategorie(code)
	if err != nil {
		gererErreurAPI(w, err)
		return
	}

	// 4. Pagination (on garde parPage dans les liens)
	page := lirePage(r)
	parPage := lireParPage(r)
	lienBase := "/categorie/" + code + "?parPage=" + strconv.Itoa(parPage) + "&"
	entreesDeLaPage, pagination := paginer(entrees, page, parPage, lienBase)

	// 5. On affiche
	donnees := DonneesPage{
		Titre:        nomCategorie(code),
		PageActive:   "collection",
		NomCategorie: nomCategorie(code),
		Entrees:      entreesDeLaPage,
		Pagination:   pagination,
	}
	afficher(w, "categorie.html", donnees)
}

// ============================================================
// PAGE À-PROPOS  —  GET /a-propos
// ============================================================
func pageAPropos(w http.ResponseWriter, r *http.Request) {
	donnees := DonneesPage{
		Titre:      "À propos",
		PageActive: "apropos",
	}
	afficher(w, "apropos.html", donnees)
}

// ============================================================
// PAGE 404  —  toutes les adresses qui n'existent pas
// ============================================================
func pageIntrouvable(w http.ResponseWriter, r *http.Request) {
	afficherErreur(w, http.StatusNotFound, "La page \""+r.URL.Path+"\" n'existe pas.")
}
