package main

// FT4 — LES FAVORIS
// La liste des favoris est un simple fichier "favoris.json" sur le serveur.
// Il contient seulement les numéros (ID) des entrées, par exemple : [12, 201, 84]
// La liste est commune à tous les visiteurs (pas de compte utilisateur).

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"
	"sync"
)

const fichierFavoris = "favoris.json"

// ------------------------------------------------------------
// Un "verrou" (mutex) : si deux personnes cliquent en même temps,
// on évite qu'elles écrivent dans le fichier au même moment.
// Lock() = je prends le verrou, Unlock() = je le rends.
// ------------------------------------------------------------
var verrouFavoris sync.Mutex

// ------------------------------------------------------------
// lireFavoris : lit le fichier et renvoie la liste des ID.
// Si le fichier n'existe pas encore, on renvoie une liste vide.
// ------------------------------------------------------------
func lireFavoris() []int {
	contenu, err := os.ReadFile(fichierFavoris)
	if err != nil {
		return []int{} // pas encore de fichier : aucun favori
	}

	var ids []int
	err = json.Unmarshal(contenu, &ids)
	if err != nil {
		log.Println("favoris.json est abîmé, on repart de zéro :", err)
		return []int{}
	}
	return ids
}

// ------------------------------------------------------------
// sauvegarderFavoris : écrit la liste des ID dans le fichier.
// MarshalIndent = JSON bien présenté, facile à lire à la main.
// ------------------------------------------------------------
func sauvegarderFavoris(ids []int) error {
	contenu, err := json.MarshalIndent(ids, "", "  ")
	if err != nil {
		return err
	}
	// 0644 = droits du fichier (lecture pour tous, écriture pour nous)
	return os.WriteFile(fichierFavoris, contenu, 0644)
}

// ------------------------------------------------------------
// estFavori : est-ce que cette ID est dans les favoris ?
// ------------------------------------------------------------
func estFavori(id int) bool {
	for _, idFavori := range lireFavoris() {
		if idFavori == id {
			return true
		}
	}
	return false
}

// ------------------------------------------------------------
// lireIDFormulaire : lit le champ "id" envoyé par un formulaire.
// Renvoie false si l'ID n'est pas un nombre valide.
// ------------------------------------------------------------
func lireIDFormulaire(r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.FormValue("id"))
	if err != nil || id < 1 {
		return 0, false
	}
	return id, true
}

// ============================================================
// AJOUTER UN FAVORI  —  POST /favoris/ajouter
// ============================================================
func ajouterFavori(w http.ResponseWriter, r *http.Request) {
	// 1. On lit l'ID envoyé par le bouton
	id, ok := lireIDFormulaire(r)
	if !ok {
		afficherErreur(w, http.StatusBadRequest, "Identifiant de favori invalide.")
		return
	}

	// 2. On ajoute l'ID s'il n'y est pas déjà
	verrouFavoris.Lock()
	ids := lireFavoris()
	dejaPresent := false
	for _, idFavori := range ids {
		if idFavori == id {
			dejaPresent = true
		}
	}
	if !dejaPresent {
		ids = append(ids, id)
	}
	err := sauvegarderFavoris(ids)
	verrouFavoris.Unlock()

	if err != nil {
		afficherErreur(w, http.StatusInternalServerError, "Impossible d'enregistrer le favori.")
		return
	}

	// 3. On renvoie l'utilisateur sur la fiche (303 = "va voir cette page")
	http.Redirect(w, r, "/entree/"+strconv.Itoa(id), http.StatusSeeOther)
}

// ============================================================
// SUPPRIMER UN FAVORI  —  POST /favoris/supprimer
// ============================================================
func supprimerFavori(w http.ResponseWriter, r *http.Request) {
	// 1. On lit l'ID envoyé par le bouton
	id, ok := lireIDFormulaire(r)
	if !ok {
		afficherErreur(w, http.StatusBadRequest, "Identifiant de favori invalide.")
		return
	}

	// 2. On fabrique une nouvelle liste SANS cet ID
	verrouFavoris.Lock()
	var nouvelleListe []int
	for _, idFavori := range lireFavoris() {
		if idFavori != id {
			nouvelleListe = append(nouvelleListe, idFavori)
		}
	}
	if nouvelleListe == nil {
		nouvelleListe = []int{} // pour écrire [] au lieu de null dans le fichier
	}
	err := sauvegarderFavoris(nouvelleListe)
	verrouFavoris.Unlock()

	if err != nil {
		afficherErreur(w, http.StatusInternalServerError, "Impossible de supprimer le favori.")
		return
	}

	// 3. On revient à la page d'où vient le clic (fiche ou liste des favoris)
	retour := r.FormValue("retour")
	if retour != "fiche" {
		http.Redirect(w, r, "/favoris", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/entree/"+strconv.Itoa(id), http.StatusSeeOther)
}

// ============================================================
// PAGE FAVORIS  —  GET /favoris
// ============================================================
func pageFavoris(w http.ResponseWriter, r *http.Request) {
	ids := lireFavoris()

	// 1. Si la liste est vide, pas besoin d'appeler l'API
	if len(ids) == 0 {
		donnees := DonneesPage{Titre: "Favoris", PageActive: "favoris"}
		afficher(w, "favoris.html", donnees)
		return
	}

	// 2. On récupère toutes les entrées en un seul appel (endpoint /all)
	toutes, err := recupererToutesLesEntrees()
	if err != nil {
		gererErreurAPI(w, err)
		return
	}

	// 3. Pour chaque ID favori, on retrouve l'entrée correspondante
	//    (dans l'ordre où les favoris ont été ajoutés)
	var favoris []Entree
	for _, id := range ids {
		for _, entree := range toutes {
			if entree.ID == id {
				favoris = append(favoris, entree)
			}
		}
	}

	donnees := DonneesPage{
		Titre:      "Favoris",
		PageActive: "favoris",
		Entrees:    favoris,
	}
	afficher(w, "favoris.html", donnees)
}
