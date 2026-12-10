# DataDex Hyrule — fetch & show

Projet étudiant Ynov « DataDex : fetch & show ».
Un site web en **Go, HTML et CSS** (sans JavaScript) qui affiche le compendium de
*The Legend of Zelda : Breath of the Wild* grâce à l'API publique **Hyrule Compendium**.

## Présentation

- **Contexte** : exploiter une API REST qui renvoie du JSON et manipuler les données **à la main en Go**.
- **Thème** : le compendium de la tablette Sheikah (créatures, monstres, matériaux, équipement, trésors).
- **Fonctionnalités** :
  - **FT1 Recherche** : sur le *nom* et la *description* d'une entrée, sans tenir compte des majuscules (`recherche.go`).
  - **FT2 Filtres cumulables** : *catégorie*, *lieu*, *objets lâchés* (oui/non) (`filtres.go`).
  - **FT3 Pagination** : 10, 20 ou 30 éléments par page, au choix de l'utilisateur (`pagination.go`).
  - **FT4 Favoris** : ajout et suppression, enregistrés dans `favoris.json` côté serveur (`favoris.go`).
  - Gestion des erreurs : pages 400, 404, 503 (API hors ligne) et 500. Le site ne plante pas si l'API est coupée.

Le site n'utilise **aucune** option de recherche, de filtre ou de pagination proposée par l'API.

## Prérequis

- [Go](https://go.dev/dl/) **1.22 ou plus récent** (pour les routes du type `GET /entree/{id}`)
- Une connexion internet (pour joindre l'API)
- Aucune bibliothèque externe : seulement la bibliothèque standard de Go.

## Installation et lancement

```bash
git clone https://github.com/Pacoclrt/datadex-zelda.git
cd datadex-zelda
go run .
```

Ouvrir ensuite **http://localhost:8080** dans le navigateur.
Pour arrêter le serveur : `Ctrl + C` dans le terminal.

Le fichier `favoris.json` est créé automatiquement au premier favori ajouté.

## Organisation des fichiers

| Fichier | Rôle |
|---|---|
| `main.go` | Charge les templates, déclare les routes, lance le serveur |
| `api.go` | Structure `Entree` et appels aux 3 endpoints de l'API |
| `pages.go` | Affichage des templates, pages d'erreur, accueil, détail, catégorie, à-propos |
| `collection.go` | Page collection (filtres + pagination) |
| `recherche.go` | FT1 : fonction de recherche et page recherche |
| `filtres.go` | FT2 : fonction de filtre et liste des lieux |
| `pagination.go` | FT3 : calcul des pages |
| `favoris.go` | FT4 : lecture/écriture de `favoris.json` et pages favoris |
| `templates/` | Pages HTML (`header.html` et `footer.html` sont communs à toutes les pages) |
| `static/style.css` | Le style « tablette Sheikah » |

## Routes du site

| Méthode | Route | Description |
|---|---|---|
| GET | `/` | Accueil : présentation et les 5 catégories |
| GET | `/collection` | Toutes les entrées, avec filtres et pagination. Paramètres : `categorie`, `lieu`, `butin` (`oui`/`non`), `parPage` (10/20/30), `page` |
| GET | `/categorie/{nom}` | Entrées d'une catégorie (`creatures`, `monsters`, `materials`, `equipment`, `treasure`), paginées |
| GET | `/entree/{id}` | Détail d'une entrée (image, description, lieux, objets lâchés, statistiques) |
| GET | `/recherche` | Résultats d'une recherche. Paramètres : `q`, `parPage`, `page` |
| GET | `/favoris` | Liste des favoris |
| POST | `/favoris/ajouter` | Ajoute l'entrée `id` aux favoris puis redirige vers sa fiche |
| POST | `/favoris/supprimer` | Retire l'entrée `id` des favoris puis redirige |
| GET | `/a-propos` | Présentation du projet et FAQ |
| GET | `/static/...` | Fichiers CSS |
| — | toute autre adresse | Page d'erreur 404 |

## API utilisée

**Hyrule Compendium API** — https://gadhagod.github.io/Hyrule-Compendium-API
Gratuite, sans clé, sans quota. Adresse de base : `https://api.hyrule-compendium.com/v3`

| Endpoint | Description | Utilisé pour |
|---|---|---|
| `GET /compendium/all` | Renvoie toutes les entrées (≈ 389) | Collection, recherche, filtres, favoris |
| `GET /compendium/category/{catégorie}` | Renvoie les entrées d'une catégorie | Page catégorie |
| `GET /compendium/entry/{id}` | Renvoie une seule entrée | Page détail |

Les images sont chargées directement depuis l'adresse donnée par l'API
(`/compendium/entry/{nom}/image`).

> Attention : l'ancienne adresse `botw-compendium.herokuapp.com` ne fonctionne plus.

## Cas limites testés

- Recherche vide ou sans résultat → message adapté
- `page` trop grande ou négative, `parPage` différent de 10/20/30 → valeur corrigée
- `/entree/abc` → erreur 400, `/entree/9999` → erreur 404, route inexistante → 404
- API hors ligne → page 503, le serveur continue de tourner
