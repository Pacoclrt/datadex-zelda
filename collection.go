package main

// La page COLLECTION : la liste de toutes les entrées du compendium,
// avec les filtres et la pagination.

import (
	"net/http"
	"net/url"
	"strconv"
)

// ============================================================
// PAGE COLLECTION  —  GET /collection
// Exemple d'adresse : /collection?categorie=monsters&lieu=Hyrule+Field&butin=oui&parPage=20&page=2
// ============================================================
func pageCollection(w http.ResponseWriter, r *http.Request) {
	// 1. On récupère toutes les entrées (endpoint /all)
	toutes, err := recupererToutesLesEntrees()
	if err != nil {
		gererErreurAPI(w, err)
		return
	}

	// 2. On lit les filtres choisis dans l'adresse
	//    (Get renvoie "" si le paramètre n'existe pas)
	categorie := r.URL.Query().Get("categorie")
	lieu := r.URL.Query().Get("lieu")
	butin := r.URL.Query().Get("butin")

	// 3. On applique les filtres (fonction écrite à la main dans filtres.go)
	filtrees := filtrer(toutes, categorie, lieu, butin)

	// 4. On lit les choix de pagination dans l'adresse
	page := lirePage(r)
	parPage := lireParPage(r)

	// 5. On fabrique le début des liens de pagination, en gardant
	//    les filtres pour ne pas les perdre en changeant de page.
	//    url.Values sert à écrire proprement "?cle=valeur&cle2=valeur2"
	parametres := url.Values{}
	if categorie != "" {
		parametres.Set("categorie", categorie)
	}
	if lieu != "" {
		parametres.Set("lieu", lieu)
	}
	if butin != "" {
		parametres.Set("butin", butin)
	}
	parametres.Set("parPage", strconv.Itoa(parPage))
	lienBase := "/collection?" + parametres.Encode() + "&"

	// 6. On garde seulement la page demandée
	entreesDeLaPage, pagination := paginer(filtrees, page, parPage, lienBase)

	// 7. On affiche
	donnees := DonneesPage{
		Titre:           "Collection",
		PageActive:      "collection",
		Entrees:         entreesDeLaPage,
		Pagination:      pagination,
		Categories:      categories,
		Lieux:           listerLieux(toutes),
		FiltreCategorie: categorie,
		FiltreLieu:      lieu,
		FiltreButin:     butin,
	}
	afficher(w, "collection.html", donnees)
}
