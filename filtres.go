package main

// FT2 — LES FILTRES
// On parcourt nous-mêmes la liste reçue de l'API et on ne garde
// que les entrées qui respectent TOUS les filtres choisis (cumulables).
// Les 3 propriétés filtrées : catégorie, lieu, objets lâchés (oui/non).

import "sort"

// ------------------------------------------------------------
// filtrer : renvoie seulement les entrées qui correspondent aux filtres.
// Un filtre vide ("") veut dire "pas de filtre" : on ne le teste pas.
// ------------------------------------------------------------
func filtrer(entrees []Entree, categorie string, lieu string, butin string) []Entree {
	var resultat []Entree

	for _, entree := range entrees {
		// --- Filtre 1 : la catégorie ---
		if categorie != "" && entree.Categorie != categorie {
			continue // pas la bonne catégorie : on passe à l'entrée suivante
		}

		// --- Filtre 2 : le lieu ---
		if lieu != "" && !contient(entree.Lieux, lieu) {
			continue // l'entrée n'est pas dans ce lieu
		}

		// --- Filtre 3 : objets lâchés ---
		aDesButins := len(entree.Butins) > 0
		if butin == "oui" && !aDesButins {
			continue // on veut des entrées qui lâchent des objets
		}
		if butin == "non" && aDesButins {
			continue // on veut des entrées qui n'en lâchent pas
		}

		// Tous les filtres sont passés : on garde l'entrée
		resultat = append(resultat, entree)
	}
	return resultat
}

// ------------------------------------------------------------
// contient : est-ce que le texte "valeur" est dans la liste ?
// ------------------------------------------------------------
func contient(liste []string, valeur string) bool {
	for _, element := range liste {
		if element == valeur {
			return true
		}
	}
	return false
}

// ------------------------------------------------------------
// listerLieux : fabrique la liste de tous les lieux (sans doublons,
// rangés par ordre alphabétique) pour remplir la liste déroulante.
// ------------------------------------------------------------
func listerLieux(entrees []Entree) []string {
	var lieux []string

	for _, entree := range entrees {
		for _, lieu := range entree.Lieux {
			// On ajoute le lieu seulement s'il n'est pas déjà dans la liste
			if !contient(lieux, lieu) {
				lieux = append(lieux, lieu)
			}
		}
	}

	sort.Strings(lieux) // ordre alphabétique
	return lieux
}
