# Filtres globaux

Les filtres décident quels titres de vos listes sont assez bons. Vous pouvez les modifier dans
l’[interface web](web-interface.md#filtres-globaux), ou dans le fichier de configuration :

```yaml
importer:
  filter:
    minImdb: 7
    minVotes: 1000
  seriesFilter:
    minImdb: 7.5
```

## Paramètres

`filter` est pour les films et `seriesFilter` pour les séries. Sans eux, un titre a besoin de `minImdb: 7` et `minVotes: 1000`.
Une liste peut remplacer certaines valeurs avec son propre `filter`.

| Paramètre | Ce qu’il faut à un titre |
| --- | --- |
| `minImdb`, `minVotes` | Cette note IMDb et ce nombre de votes |
| `minMetacritic`, `minRottenTomatoes` | Cette note, s’il en a une |
| `minTrakt`, `minLetterboxd` | Cette note, s’il en a une : 0 à 100 sur Trakt, 0 à 5 sur Letterboxd. Demande une clé MDBList |
| `minAnilist` | Cette note d’[AniList](https://anilist.co) de 0 à 100, si c’est un anime qui en a une |
| `minScores` | Une note sur ce nombre de sites, parmi IMDb, Rotten Tomatoes, Metacritic, Trakt et Letterboxd |
| `minRuntime`, `minYear` | Cette durée en minutes, et cette année |
| `minUserRating` | Cette note de l’utilisateur de Letterboxd, de 0,5 à 5 |
| `genres`, `excludeGenres` | Un de ces genres, et aucun de ceux-là. Les noms sont en anglais, comme `Comedy` |
| `limit` | Être parmi les premiers titres de la liste (100, ou 0 pour 1000) |
| `exclude` | Aucune règle qui soit vraie |

## Règles

`exclude` contient des règles dans le [langage Expr](https://expr-lang.org/docs/language-definition) pour tout le reste :

```yaml
exclude:
  - 'Year > Now().Year()'
  - '"Horror" in Genre && Ratings.Imdb < 8'
```

Les règles peuvent utiliser `Type`, `Title`, `OtherTitle` (une traduction entre parenthèses, seulement pour les flux et AniList),
`Year`, `Genre`, `Language`, `Runtime`, `ImdbVotes`, `CountRatings`, `Ratings.Imdb`, `Ratings.Metacritic`,
`Ratings.RottenTomatoes`, `Ratings.Trakt`, `Ratings.Letterboxd`, `Ratings.Anilist`, `UserRating`, `Imdb`, `Tmdb`, `Tvdb` et, pour
les séries, `Seasons`, `Status` et `Network`. `Ratings.Sites()` est le nombre de sites avec une note. Une note absente vaut 0.

### Exemples

Un titre est rejeté quand la règle est vraie. L’éditeur de l’interface web a les mêmes, sous **Exemples**.

```expr
// Pas encore sorti
Year > Now().Year()

// Horreur avec une note basse
"Horror" in Genre && Ratings.Imdb < 8

// Sans notes des critiques
Ratings.Metacritic == 0 && Ratings.RottenTomatoes == 0

// Peu de votes, sauf si d’autres sites l’aiment
ImdbVotes < 2000 && !(Ratings.Letterboxd >= 3.8 && Ratings.Trakt >= 65)

// Films de plus de 3 heures
Type == "movie" && Runtime > 180

// Pas en anglais
!("English" in Language)

// Séries terminées avec beaucoup de saisons
Type == "series" && Status == "ended" && Seasons > 10
```

## Presque acceptés

Avec `importer.nearMisses: true`, Seekerr vous signale les titres qui ont failli être ajoutés, pour que vous décidiez. Ils passent
tous les filtres sauf une note, qui est au plus 10 % trop basse : « Trakt : 67, sous 70 ». `import --dry-run` les montre toujours.
Dans l’interface web, **Ajouter** dans l’[historique](web-interface.md#historique) en ajoute un malgré tout. Cela ne fonctionne
que pour les filtres simples de note, pas pour les règles `exclude`.

## D’où viennent les notes

| | MDBList | OMDb |
| --- | --- | --- |
| Notes | IMDb, Rotten Tomatoes, Metacritic, Trakt, Letterboxd | IMDb, Rotten Tomatoes, Metacritic |
| `Language` dans les règles | La langue d’origine | Toutes les langues |

Une clé suffit, et [MDBList](https://mdblist.com/preferences/#api) est la meilleure. Avec les deux, Seekerr interroge MDBList, et
[OMDb](https://www.omdbapi.com/apikey.aspx) seulement quand MDBList :

- ne connaît pas le titre, ou n’a pas sa note IMDb, ses genres ou sa langue
- refuse, par exemple quand sa limite quotidienne est atteinte

OMDb n’a ni Trakt ni Letterboxd. Donc, quand MDBList refuse et que votre filtre les utilise, ou utilise `minScores`, les titres
attendent la prochaine importation. Ils attendent aussi quand OMDb refuse. La page et la notification `PROBLEMS` vous le
signalent. Une note inconnue n’ajoute jamais un titre par erreur.

Les clés gratuites des deux services permettent 1000 appels par jour. Seekerr garde chaque réponse pendant un jour, et demande à
MDBList jusqu’à 50 titres à la fois. MDBList refuse aussi trop d’appels en peu de temps. Seekerr cesse alors de l’interroger
pendant une minute ou plus.

Presque tous les films ont une note sur Trakt et Letterboxd, utilisez donc un `minScores` plus élevé avec MDBList.

## AniList

AniList a une entrée pour chaque saison d’un anime. Seekerr trouve la bonne série avec les ID de
[Fribb/anime-lists](https://github.com/Fribb/anime-lists) (ODbL), qu’il télécharge une fois par jour. Un titre d’une liste
AniList a la note de cette saison, et les autres celle de la première saison.

Ces notes ne sont lues que si un filtre les utilise. AniList permet 30 appels par minute, donc une première importation avec
beaucoup d’anime prend quelques minutes. Elles ne comptent pas pour `minScores`.
