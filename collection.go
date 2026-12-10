package main

// La page COLLECTION : la liste de toutes les entrées du compendium.

import (
	"net/http"
	"net/url"
	"strconv"
)

// ============================================================
// PAGE COLLECTION  —  GET /collection
// ============================================================
func pageCollection(w http.ResponseWriter, r *http.Request) {
	// 1. On récupère toutes les entrées (endpoint /all)
	toutes, err := recupererToutesLesEntrees()
	if err != nil {
		gererErreurAPI(w, err)
		return
	}

	// 2. On lit les choix de pagination dans l'adresse
	page := lirePage(r)
	parPage := lireParPage(r)

	// 3. On fabrique le début des liens de pagination
	//    url.Values sert à écrire proprement "?cle=valeur&cle2=valeur2"
	parametres := url.Values{}
	parametres.Set("parPage", strconv.Itoa(parPage))
	lienBase := "/collection?" + parametres.Encode() + "&"

	// 4. On garde seulement la page demandée
	entreesDeLaPage, pagination := paginer(toutes, page, parPage, lienBase)

	// 5. On affiche
	donnees := DonneesPage{
		Titre:      "Collection",
		PageActive: "collection",
		Entrees:    entreesDeLaPage,
		Pagination: pagination,
	}
	afficher(w, "collection.html", donnees)
}
