package main

// FT3 — LA PAGINATION
// On découpe une longue liste en "pages" de 10, 20 ou 30 éléments.
// Tout est calculé à la main en Go (on n'utilise pas la pagination de l'API).

import (
	"net/http"
	"strconv"
)

// ------------------------------------------------------------
// Pagination : tout ce dont le template a besoin pour dessiner
// les boutons "Précédent", "1 2 3 ...", "Suivant".
// ------------------------------------------------------------
type Pagination struct {
	PageActuelle int   // la page affichée (commence à 1)
	NbPages      int   // nombre total de pages
	ParPage      int   // nombre d'éléments par page (10, 20 ou 30)
	Total        int   // nombre total d'éléments (toutes pages confondues)
	Pages        []int // la liste des numéros de pages : [1, 2, 3, ...]

	APrecedente    bool // y a-t-il une page avant ?
	ASuivante      bool // y a-t-il une page après ?
	PagePrecedente int
	PageSuivante   int

	// Début de l'adresse des liens, avec les autres paramètres déjà dedans.
	// Exemple : "/collection?categorie=monsters&parPage=20&"
	// Le template n'a plus qu'à ajouter "page=3" à la fin.
	LienBase string
}

// Les seules valeurs autorisées pour "éléments par page"
var choixParPage = []int{10, 20, 30}

// ------------------------------------------------------------
// lireParPage : lit "parPage" dans l'adresse (ex : ?parPage=20).
// Si la valeur est absente ou bizarre, on prend 10.
// ------------------------------------------------------------
func lireParPage(r *http.Request) int {
	texte := r.URL.Query().Get("parPage")
	nombre, err := strconv.Atoi(texte)
	if err != nil {
		return 10
	}

	// On vérifie que le nombre fait partie des choix autorisés
	for _, choix := range choixParPage {
		if nombre == choix {
			return nombre
		}
	}
	return 10
}

// ------------------------------------------------------------
// lirePage : lit "page" dans l'adresse (ex : ?page=3).
// Si la valeur est absente ou plus petite que 1, on prend la page 1.
// ------------------------------------------------------------
func lirePage(r *http.Request) int {
	texte := r.URL.Query().Get("page")
	nombre, err := strconv.Atoi(texte)
	if err != nil || nombre < 1 {
		return 1
	}
	return nombre
}

// ------------------------------------------------------------
// paginer : renvoie uniquement les éléments de la page demandée,
// plus les informations de pagination.
//
// Exemple avec 45 éléments et 20 par page :
//
//	page 1 => éléments 0 à 19
//	page 2 => éléments 20 à 39
//	page 3 => éléments 40 à 44   (3 pages au total)
//
// ------------------------------------------------------------
func paginer(entrees []Entree, page int, parPage int, lienBase string) ([]Entree, Pagination) {
	total := len(entrees)

	// 1. Nombre de pages = total divisé par parPage, arrondi au-dessus
	nbPages := total / parPage
	if total%parPage != 0 {
		nbPages = nbPages + 1
	}
	if nbPages == 0 {
		nbPages = 1 // même vide, on affiche "page 1 sur 1"
	}

	// 2. Si on demande une page trop grande, on va à la dernière
	if page > nbPages {
		page = nbPages
	}

	// 3. On calcule la position du premier et du dernier élément
	debut := (page - 1) * parPage
	fin := debut + parPage
	if fin > total {
		fin = total
	}

	// 4. On découpe la liste : entrees[debut:fin]
	morceau := entrees[debut:fin]

	// 5. On prépare la liste des numéros de pages [1, 2, ..., nbPages]
	var pages []int
	for numero := 1; numero <= nbPages; numero++ {
		pages = append(pages, numero)
	}

	// 6. On remplit la structure Pagination
	pagination := Pagination{
		PageActuelle:   page,
		NbPages:        nbPages,
		ParPage:        parPage,
		Total:          total,
		Pages:          pages,
		APrecedente:    page > 1,
		ASuivante:      page < nbPages,
		PagePrecedente: page - 1,
		PageSuivante:   page + 1,
		LienBase:       lienBase,
	}
	return morceau, pagination
}
