# Listes

Une liste est l’endroit où Seekerr trouve des titres. Vous pouvez les modifier dans l’[interface web](web-interface.md#listes),
ou dans le fichier de configuration, sous `importer.lists` :

```yaml
importer:
  lists:
    popular:
      type: mdblist
      url: "https://mdblist.com/lists/linaspurinis/top-watched-movies-of-the-week"
```

## Types

`media` vaut `movie` (par défaut), `series` ou `both`.

| Type | Contient | Exemple de `url` | Remarques |
| --- | --- | --- | --- |
| `mdblist` | films, séries | `https://mdblist.com/lists/user/name` | Toute liste publique, sans clé |
| `tmdb` | films, séries | `tmdb://trending`, `https://www.themoviedb.org/list/123` | Clé gratuite. Aussi `popular`, `top_rated`, `now_playing`, `upcoming`, `on_the_air`, `airing_today` |
| `trakt` | films, séries | `trakt://trending`, `https://trakt.tv/users/name/lists/list`, `.../users/name/watchlist` | Demande un ID client. Aussi `popular`, `anticipated`, `boxoffice` |
| `letterboxd` | films | `https://letterboxd.com/user/` | Ce qu’un utilisateur a vu récemment. Utilisez `minUserRating` pour ses favoris |
| `letterboxd` | films | `.../user/watchlist/`, `.../user/list/name/` | Expérimental : il lit le site, et peut donc cesser de fonctionner |
| `anilist` | séries d’anime, films | `anilist://trending`, `https://anilist.co/user/name/animelist/Planning` | Sans clé. Aussi `popular`, `top_rated`, `airing`, et les autres listes d’un utilisateur |
| `imdb` | films, séries | `watchlist.csv` | Une liste [exportée d’IMDb](https://www.imdb.com/exports/), à côté du fichier de configuration. IMDb bloque la lecture de ses pages |
| `rss` | films, séries | `https://example.com/rss` | Noms de versions ou simples titres |

## Qualité et dossier d’une liste

Une liste peut avoir ses propres `quality`, `rootFolder` et, pour les séries, `monitor`. Ils remplacent ceux de Radarr ou de
Sonarr :

```yaml
lists:
  anime:
    type: mdblist
    media: series
    url: "https://mdblist.com/lists/snoak/trending-anime-shows"
    quality: Anime
    rootFolder: /tv/Anime
    monitor: all
```

## Désactiver une liste

Avec `enabled: false`, les importations ignorent la liste, mais ses paramètres restent dans le fichier. Par défaut, les listes
sont activées.

```yaml
lists:
  popular:
    enabled: false
    type: mdblist
    url: "https://mdblist.com/lists/linaspurinis/top-watched-movies-of-the-week"
```

## Flux d’anime

Les flux d’anime ont souvent des titres japonais, que Sonarr ne connaît pas. Avec `anime: true`, une liste de type `rss` les
cherche d’abord dans [AniList](filters.md#anilist). La première importation d’un flux peut prendre quelques minutes.

## Ordre

Les listes sont importées par ordre alphabétique, donc un titre présent dans plusieurs listes reçoit les paramètres de la première
qui l’accepte.
