package main

// FT1 — LA RECHERCHE
// On cherche un texte dans 2 propriétés de chaque entrée :
// son NOM et sa DESCRIPTION. Tout est fait à la main en Go.

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// ------------------------------------------------------------
// rechercher : renvoie les entrées dont le nom OU la description
// contient le texte cherché. Majuscules et minuscules sont ignorées
// ("LYNEL", "Lynel" et "lynel" donnent le même résultat).
// ------------------------------------------------------------
func rechercher(entrees []Entree, texte string) []Entree {
	// On met tout en minuscules et on enlève les espaces autour
	texte = strings.ToLower(strings.TrimSpace(texte))

	var resultat []Entree
	for _, entree := range entrees {
		nom := strings.ToLower(entree.Nom)
		description := strings.ToLower(entree.Description)

		// Propriété 1 : le nom   /   Propriété 2 : la description
		if strings.Contains(nom, texte) || strings.Contains(description, texte) {
			resultat = append(resultat, entree)
		}
	}
	return resultat
}

// ============================================================
// PAGE RECHERCHE  —  GET /recherche?q=texte
// ============================================================
func pageRecherche(w http.ResponseWriter, r *http.Request) {
	// 1. On lit le texte cherché (le "q" de l'adresse)
	texte := strings.TrimSpace(r.URL.Query().Get("q"))

	// 2. Recherche vide : on affiche juste la page avec un message
	if texte == "" {
		donnees := DonneesPage{
			Titre:      "Recherche",
			PageActive: "recherche",
		}
		afficher(w, "recherche.html", donnees)
		return
	}

	// 3. On récupère toutes les entrées (endpoint /all)
	toutes, err := recupererToutesLesEntrees()
	if err != nil {
		gererErreurAPI(w, err)
		return
	}

	// 4. On cherche
	trouvees := rechercher(toutes, texte)

	// 5. Pagination des résultats (on garde "q" dans les liens)
	page := lirePage(r)
	parPage := lireParPage(r)
	parametres := url.Values{}
	parametres.Set("q", texte)
	parametres.Set("parPage", strconv.Itoa(parPage))
	lienBase := "/recherche?" + parametres.Encode() + "&"
	entreesDeLaPage, pagination := paginer(trouvees, page, parPage, lienBase)

	// 6. On affiche
	donnees := DonneesPage{
		Titre:      "Recherche : " + texte,
		PageActive: "recherche",
		Recherche:  texte,
		Entrees:    entreesDeLaPage,
		Pagination: pagination,
	}
	afficher(w, "recherche.html", donnees)
}
