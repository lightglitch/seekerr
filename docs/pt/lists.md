# Listas

Uma lista é onde o Seekerr encontra títulos. Pode editá-las na [interface web](web-interface.md#listas), ou no ficheiro de
configuração, em `importer.lists`:

```yaml
importer:
  lists:
    popular:
      type: mdblist
      url: "https://mdblist.com/lists/linaspurinis/top-watched-movies-of-the-week"
```

## Tipos

`media` é `movie` (predefinido), `series` ou `both`.

| Tipo | Tem | Exemplo de `url` | Notas |
| --- | --- | --- | --- |
| `mdblist` | filmes, séries | `https://mdblist.com/lists/user/name` | Qualquer lista pública, sem chave |
| `tmdb` | filmes, séries | `tmdb://trending`, `https://www.themoviedb.org/list/123` | Chave gratuita. Também `popular`, `top_rated`, `now_playing`, `upcoming`, `on_the_air`, `airing_today` |
| `trakt` | filmes, séries | `trakt://trending`, `https://trakt.tv/users/name/lists/list`, `.../users/name/watchlist` | Precisa de um ID de cliente. Também `popular`, `anticipated`, `boxoffice` |
| `letterboxd` | filmes | `https://letterboxd.com/user/` | O que um utilizador viu ultimamente. Use `minUserRating` para os seus favoritos |
| `letterboxd` | filmes | `.../user/watchlist/`, `.../user/list/name/` | Experimental: lê o site, por isso pode deixar de funcionar |
| `anilist` | séries de anime, filmes | `anilist://trending`, `https://anilist.co/user/name/animelist/Planning` | Sem chave. Também `popular`, `top_rated`, `airing`, e as outras listas de um utilizador |
| `imdb` | filmes, séries | `watchlist.csv` | Uma lista [exportada do IMDb](https://www.imdb.com/exports/), ao lado do ficheiro de configuração. O IMDb bloqueia a leitura das suas páginas |
| `rss` | filmes, séries | `https://example.com/rss` | Nomes de lançamentos ou títulos simples |

## Qualidade e pasta de uma lista

Uma lista pode ter os seus próprios `quality`, `rootFolder` e, para séries, `monitor`. Substituem os do Radarr ou do Sonarr:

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

## Desativar uma lista

Com `enabled: false`, as importações ignoram a lista, mas as suas definições ficam no ficheiro. Por omissão, as listas estão
ativadas.

```yaml
lists:
  popular:
    enabled: false
    type: mdblist
    url: "https://mdblist.com/lists/linaspurinis/top-watched-movies-of-the-week"
```

## Feeds de anime

Os feeds de anime têm muitas vezes títulos japoneses, que o Sonarr não conhece. Com `anime: true`, uma lista do tipo `rss`
procura-os primeiro no [AniList](filters.md#anilist). A primeira importação de um feed pode demorar alguns minutos.

## Ordem

As listas são importadas por ordem alfabética, por isso um título que está em várias listas recebe as definições da primeira que
o aceita.
