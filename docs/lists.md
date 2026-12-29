# Lists

A list is where Seekerr finds titles. You can edit them in the [web interface](web-interface.md#lists), or in the configuration
file, under `importer.lists`:

```yaml
importer:
  lists:
    popular:
      type: mdblist
      url: "https://mdblist.com/lists/linaspurinis/top-watched-movies-of-the-week"
```

## Types

`media` is `movie` (default), `series` or `both`.

| Type | Has | Example of `url` | Notes |
| --- | --- | --- | --- |
| `mdblist` | movies, series | `https://mdblist.com/lists/user/name` | Any public list, no key needed |
| `tmdb` | movies, series | `tmdb://trending`, `https://www.themoviedb.org/list/123` | Free key. Also `popular`, `top_rated`, `now_playing`, `upcoming`, `on_the_air`, `airing_today` |
| `trakt` | movies, series | `trakt://trending`, `https://trakt.tv/users/name/lists/list`, `.../users/name/watchlist` | Needs a client ID. Also `popular`, `anticipated`, `boxoffice` |
| `letterboxd` | movies | `https://letterboxd.com/user/` | What a user watched lately. Use `minUserRating` for their favorites |
| `letterboxd` | movies | `.../user/watchlist/`, `.../user/list/name/` | Experimental: it reads the website, so it can stop working |
| `anilist` | anime series, movies | `anilist://trending`, `https://anilist.co/user/name/animelist/Planning` | No key needed. Also `popular`, `top_rated`, `airing`, and the other lists of a user |
| `imdb` | movies, series | `watchlist.csv` | A list [exported from IMDb](https://www.imdb.com/exports/), next to the configuration file. IMDb blocks reading its pages |
| `rss` | movies, series | `https://example.com/rss` | Release names or plain titles |

## Quality and folder of a list

A list can have its own `quality`, `rootFolder` and, for series, `monitor`. They replace the ones of Radarr or Sonarr:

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

## Disable a list

With `enabled: false`, imports skip the list, but its settings stay in the file. Lists are enabled by default.

```yaml
lists:
  popular:
    enabled: false
    type: mdblist
    url: "https://mdblist.com/lists/linaspurinis/top-watched-movies-of-the-week"
```

## Feeds of anime

Feeds of anime often have Japanese titles, which Sonarr does not know. With `anime: true`, a list of type `rss` finds them
in [AniList](filters.md#anilist) first. The first import of a feed can take some minutes.

## Order

Lists run in alphabetical order, so an item in several lists gets the settings of the first one that accepts it.
