package main

// Ce fichier s'occupe de TOUT ce qui touche à l'API Hyrule Compendium :
//   - la structure d'une entrée (Entree)
//   - les 3 fonctions qui appellent les 3 endpoints de l'API

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"sort"
	"strconv"
	"time"
)

// ------------------------------------------------------------
// Adresse de base de l'API (sans "/" à la fin)
// ------------------------------------------------------------
const adresseAPI = "https://api.hyrule-compendium.com/v3/compendium"

// ------------------------------------------------------------
// Les erreurs possibles quand on appelle l'API.
// On les crée une seule fois ici pour pouvoir les reconnaître
// plus tard (avec errors.Is) et afficher la bonne page d'erreur.
// ------------------------------------------------------------
var erreurAPIHorsLigne = errors.New("l'API ne répond pas")
var erreurIntrouvable = errors.New("cette entrée n'existe pas")

// ------------------------------------------------------------
// Une "Entree" = une fiche du compendium (un monstre, une arme...).
// Le texte entre `...` dit à Go quel champ JSON va dans quel champ Go.
// ------------------------------------------------------------
type Entree struct {
	ID          int      `json:"id"`
	Nom         string   `json:"name"`
	Categorie   string   `json:"category"`
	Description string   `json:"description"`
	Image       string   `json:"image"`
	Lieux       []string `json:"common_locations"`
	Butins      []string `json:"drops"`
	Comestible  bool     `json:"edible"`
	DLC         bool     `json:"dlc"`

	// Ces champs n'existent que pour certaines catégories
	// (matériaux et équipement). Sinon ils restent vides / à zéro.
	CoeursRendus float64    `json:"hearts_recovered"`
	EffetCuisine string     `json:"cooking_effect"`
	Proprietes   Proprietes `json:"properties"`
}

// Les statistiques d'un équipement (épée, bouclier, arc...)
type Proprietes struct {
	Attaque float64 `json:"attack"`
	Defense float64 `json:"defense"`
}

// ------------------------------------------------------------
// L'API renvoie toujours ses données dans une "boîte" appelée "data".
// Exemple : { "data": [ {...}, {...} ] }
// On a donc besoin de ces deux petites structures pour lire la réponse.
// ------------------------------------------------------------
type reponseListe struct {
	Data []Entree `json:"data"` // plusieurs entrées
}

type reponseUneEntree struct {
	Data Entree `json:"data"` // une seule entrée
}

// ------------------------------------------------------------
// Le "client HTTP" qui fait les appels.
// Timeout = 10 secondes : si l'API ne répond pas, on abandonne
// au lieu d'attendre pour toujours.
// ------------------------------------------------------------
var clientHTTP = http.Client{Timeout: 10 * time.Second}

// ------------------------------------------------------------
// telecharger : appelle une adresse et renvoie le texte de la réponse.
// C'est la fonction commune aux 3 endpoints.
// ------------------------------------------------------------
func telecharger(adresse string) ([]byte, error) {
	// 1. On envoie la requête GET
	reponse, err := clientHTTP.Get(adresse)
	if err != nil {
		// Pas d'internet, API éteinte, trop long... => hors ligne
		return nil, erreurAPIHorsLigne
	}
	// On fermera la réponse à la fin de la fonction (obligatoire en Go)
	defer reponse.Body.Close()

	// 2. On regarde le code HTTP renvoyé par l'API
	if reponse.StatusCode == http.StatusNotFound { // 404
		return nil, erreurIntrouvable
	}
	if reponse.StatusCode != http.StatusOK { // tout sauf 200
		return nil, erreurAPIHorsLigne
	}

	// 3. On lit tout le contenu de la réponse
	contenu, err := io.ReadAll(reponse.Body)
	if err != nil {
		return nil, erreurAPIHorsLigne
	}
	return contenu, nil
}

// ------------------------------------------------------------
// ENDPOINT 1 : /compendium/all
// Récupère TOUTES les entrées du jeu (environ 390).
// ------------------------------------------------------------
func recupererToutesLesEntrees() ([]Entree, error) {
	contenu, err := telecharger(adresseAPI + "/all")
	if err != nil {
		return nil, err
	}

	// On transforme le JSON en structures Go
	var reponse reponseListe
	err = json.Unmarshal(contenu, &reponse)
	if err != nil {
		return nil, erreurAPIHorsLigne
	}

	// On trie par numéro (ID) pour avoir un ordre stable : 1, 2, 3...
	trierParID(reponse.Data)
	return reponse.Data, nil
}

// ------------------------------------------------------------
// ENDPOINT 2 : /compendium/category/{categorie}
// Récupère les entrées d'UNE catégorie (ex : "monsters").
// ------------------------------------------------------------
func recupererCategorie(categorie string) ([]Entree, error) {
	contenu, err := telecharger(adresseAPI + "/category/" + categorie)
	if err != nil {
		return nil, err
	}

	var reponse reponseListe
	err = json.Unmarshal(contenu, &reponse)
	if err != nil {
		return nil, erreurAPIHorsLigne
	}

	trierParID(reponse.Data)
	return reponse.Data, nil
}

// ------------------------------------------------------------
// ENDPOINT 3 : /compendium/entry/{id}
// Récupère UNE seule entrée grâce à son numéro.
// ------------------------------------------------------------
func recupererEntree(id int) (Entree, error) {
	// strconv.Itoa transforme le nombre en texte (ex : 12 => "12")
	contenu, err := telecharger(adresseAPI + "/entry/" + strconv.Itoa(id))
	if err != nil {
		return Entree{}, err
	}

	var reponse reponseUneEntree
	err = json.Unmarshal(contenu, &reponse)
	if err != nil {
		return Entree{}, erreurAPIHorsLigne
	}
	return reponse.Data, nil
}

// ------------------------------------------------------------
// trierParID : range les entrées de la plus petite à la plus grande ID.
// sort.Slice a besoin d'une petite fonction qui dit
// "est-ce que l'élément i doit passer avant l'élément j ?"
// ------------------------------------------------------------
func trierParID(entrees []Entree) {
	sort.Slice(entrees, func(i, j int) bool {
		return entrees[i].ID < entrees[j].ID
	})
}
