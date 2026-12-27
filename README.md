# seekerr

Adds good movies to Radarr and good series to Sonarr, from lists on the internet.

[![GitHub issues](https://img.shields.io/github/issues/lightglitch/seekerr.svg?maxAge=60&style=flat-square)](https://github.com/lightglitch/seekerr/issues)
[![GitHub pull requests](https://img.shields.io/github/issues-pr/lightglitch/seekerr.svg?maxAge=60&style=flat-square)](https://github.com/lightglitch/seekerr/pulls)
[![MIT](https://img.shields.io/badge/license-MIT-blue.svg?maxAge=60&style=flat-square)](LICENSE)
[![Github Releases](https://img.shields.io/github/downloads/lightglitch/seekerr/total.svg?maxAge=60&style=flat-square)](https://github.com/lightglitch/seekerr/releases/)

Seekerr reads your lists, gets the ratings of each title from OMDb, drops the ones that do not pass your
filters and adds the rest. It can tell you about it on Discord, Gotify, Slack or Telegram.

- [Quick start](#quick-start)
- [Commands](#commands)
- [Configuration](#configuration)
  - [Lists](#lists)
  - [Filters](#filters)
  - [Notifications](#notifications)
  - [Environment variables](#environment-variables)
- [Web page](#web-page)
- [Upgrading from version 1](docs/migrating-to-v2.md)
- [Development](#development)
- [Credits and license](#credits-and-license)

## Quick start

You need [Radarr](https://radarr.video), [Sonarr 4](https://sonarr.tv) or both, and a
[free OMDb key](https://www.omdbapi.com/apikey.aspx).

With Docker, copy [docker-compose.yml](docker-compose.yml) to an empty folder and run:

```sh
docker compose run --rm seekerr init               # asks a few questions and creates config/seekerr.yaml
docker compose run --rm seekerr check              # tests the keys, services and lists
docker compose run --rm seekerr import --dry-run   # shows what would be added
docker compose up -d                               # imports every two hours
```

Without Docker, download a [release](https://github.com/lightglitch/seekerr/releases) and run `seekerr init`,
`seekerr check`, `seekerr import --dry-run` and `seekerr cron`.

Seekerr does not start a search until you turn on `searchForMovie` or `searchForMissing`. New titles are monitored
though, so Radarr and Sonarr can still download them when a release shows up. Set `monitored: false` for Radarr and
`monitor: none` for Sonarr to only fill the library.

On Linux, Docker creates the configuration as root: run `sudo chown $USER config/seekerr.yaml` to edit it.

## Commands

| Command | What it does |
| --- | --- |
| `seekerr init` | Creates a configuration file, with the profiles and folders of your Radarr and Sonarr |
| `seekerr check` | Tests everything without changing anything. `--notify` also sends a test message |
| `seekerr import` | Imports once. `--dry-run` only shows the result, `--list name` uses a single list |
| `seekerr cron` | Keeps running and imports on a schedule |
| `seekerr version` | Prints the version |

Use `--config file` for a configuration that is not in `config/seekerr.yaml`, and `--help` for all options.

## Configuration

[config/seekerr.sample.yaml](config/seekerr.sample.yaml) has every setting with an explanation. This is enough to start:

```yaml
services:
  radarr:
    url: "http://192.168.1.100:7878"
    apiKey: "your-key"
    quality: "HD-1080p"
  omdb:
    apiKey: "your-key"

importer:
  filter:
    minImdb: 7
    minVotes: 1000
  lists:
    popular:
      type: mdblist
      url: "https://mdblist.com/lists/linaspurinis/top-watched-movies-of-the-week"
```

### Lists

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

Feeds of anime often have Japanese titles, which Sonarr does not know. With `anime: true`, a list of type `rss` finds them
in [AniList](#anilist) first. The first import of a feed can take some minutes.

Lists run in alphabetical order, so an item in several lists gets the settings of the first one that accepts it.

### Filters

`filter` is for movies and `seriesFilter` for series. Without them, an item needs `minImdb: 7` and `minVotes: 1000`. A list can replace single values with its own `filter`.

| Setting | An item needs |
| --- | --- |
| `minImdb`, `minVotes` | This IMDb rating and number of votes |
| `minMetacritic`, `minRottenTomatoes` | This score, if it has one |
| `minTrakt`, `minLetterboxd` | This score, if it has one: 0 to 100 on Trakt, 0 to 5 on Letterboxd. Needs an MDBList key |
| `minAnilist` | This [AniList](https://anilist.co) score from 0 to 100, if it is an anime with a score |
| `minScores` | A score on this many sites, out of IMDb, Rotten Tomatoes, Metacritic, Trakt and Letterboxd |
| `minRuntime`, `minYear` | This length in minutes, and year |
| `minUserRating` | This rating from the Letterboxd user, from 0.5 to 5 |
| `genres`, `excludeGenres` | One of these genres, and none of these |
| `limit` | To be in the first items of the list (100, or 0 for 1000) |
| `exclude` | No rule that is true |

`exclude` has rules in the [Expr language](https://expr-lang.org/docs/language-definition) for everything else:

```yaml
exclude:
  - 'Year > Now().Year()'
  - '"Horror" in Genre && Ratings.Imdb < 8'
  - 'Ratings.Metacritic == 0 && Ratings.RottenTomatoes == 0'
  - 'ImdbVotes < 2000 && !(Ratings.Letterboxd >= 3.8 && Ratings.Trakt >= 65)'
  - 'Type == "series" && Status == "ended" && Seasons > 10'
```

Rules can use `Type`, `Title`, `OtherTitle` (a translation in brackets, only from feeds and AniList), `Year`, `Genre`, `Language`, `Runtime`, `ImdbVotes`, `CountRatings`, `Ratings.Imdb`,
`Ratings.Metacritic`, `Ratings.RottenTomatoes`, `Ratings.Trakt`, `Ratings.Letterboxd`, `Ratings.Anilist`, `UserRating`, `Imdb`, `Tmdb`, `Tvdb` and, for series, `Seasons`,
`Status` and `Network`. `Ratings.Sites()` is the number of sites with a score. A rating that does
not exist is 0.

#### Near misses

With `importer.nearMisses: true`, Seekerr tells you about items that were almost added, so you can decide yourself. These
pass every filter but one score, which is at most 10% too low: "Trakt 67 is below 70". `import --dry-run` always shows
them. This only works for the simple score filters, not for `exclude` rules.

#### Trakt and Letterboxd ratings

OMDb only has IMDb, Rotten Tomatoes and Metacritic. For the ratings of Trakt and Letterboxd, get a free key in your
[MDBList preferences](https://mdblist.com/preferences/#api) and set `services.mdblist.apiKey`. MDBList also fills in
scores that OMDb is missing. Almost every movie has a score on Trakt and Letterboxd, so use a higher `minScores` with it.

#### AniList

AniList has an entry for each season of an anime. Seekerr finds the right series with the IDs of
[Fribb/anime-lists](https://github.com/Fribb/anime-lists) (ODbL), which it downloads once a day. An item of an AniList
list has the score of that season, and other items the one of the first season.

These scores are only read when a filter uses them. AniList allows 30 calls per minute, so a first import with many anime
takes some minutes. They do not count for `minScores`.

### Notifications

```yaml
notifications:
  gotify:
    webhook: "http://192.168.1.100:8070/message?token=XXXX"
    events: [ADDED_MOVIE, ADDED_SERIES, PROBLEMS]
```

| Service | `webhook` |
| --- | --- |
| `discord` | `https://discord.com/api/webhooks/...`, from the settings of a channel |
| `gotify` | `http://host/message?token=XXXX`, with the token of an application |
| `slack` | `https://hooks.slack.com/services/...` |
| `telegram` | `https://api.telegram.org/bot<token>/sendMessage?chat_id=<id>` |

| Event | When |
| --- | --- |
| `ADDED_MOVIE`, `ADDED_SERIES` | Something was added, one message each |
| `NEAR_MISSES` | There are new [near misses](#near-misses), in one message |
| `PROBLEMS` | A list or service stopped working or works again, or an item could not be added. Only once for each problem |
| `FINISH_ALL_FEEDS` | An import added something, in one message |
| `START_FEED`, `FINISH_FEED` | The same for each list |

Without `events`, all of them are sent. `seekerr check --notify` sends a test message.

### Saved data

Seekerr keeps ratings, what it already told you and the last 100 imports in a database next to the configuration, such as
`seekerr.db`. So a restart does not repeat messages, or use up the daily limit of OMDb. You can delete it.

### Environment variables

Settings outside of filters and lists can come from the environment, which is useful for keys. Use capitals and `_`:
`services.radarr.apiKey` is `SEEKERR_SERVICES_RADARR_APIKEY`. `SEEKERR_CONFIG_PATH` is the folder of the configuration.

## Web page

`seekerr cron` can also serve a page with the progress of an import, the state of your lists and services, and the last
100 imports with the reason for each result. It has buttons to start an import or a dry run, and it can change the
settings. Turn it on with:

```yaml
web:
  enabled: true
```

Then open port 8484 of that computer. With Docker, also publish the port, see [docker-compose.yml](docker-compose.yml).

**The page has no sign-in.** Everybody who can open it can start imports and change the settings. Use it only in a
network that you trust, and never open the port to the internet. To add a sign-in, put it behind a proxy: there is a
[complete example with Tinyauth](examples/tinyauth). When you give it a name in a proxy, add the name to `web.hosts`.

Titles have a poster, a synopsis, ratings and links to other sites. A rating is green when it reaches the minimum of the
filter of its list, red when it is below, and grey without a minimum. This uses the current settings, and does not know
your rules. Your browser loads the posters from TMDB, TheTVDB and Amazon (for IMDb), which can see your IP address.

Radarr and Sonarr have a button to test the address, key, profile and folder before you save them.

Changes on the page go to the configuration file, which keeps its comments, and work without a restart. The file from
before is next to it, and ends in `.bak`. The page never shows keys, webhooks and addresses of feeds, but can replace
them. The settings in `web` and `logger` can only be changed in the file, followed by a restart.

The menu at the bottom of the side bar has the theme: light, dark or the one of your system, in six colours. Behind a
proxy with sign-in, it also shows who you are, from the headers `Remote-User`, `Remote-Name` and `Remote-Email`. The
name is only shown, it gives no permissions.

## Development

You need Go. The version is in [go.mod](go.mod), and Go downloads it by itself.

```sh
go build .       # creates seekerr
go test ./...    # uses fake services, so it needs no keys
go run . check   # uses config/seekerr.yaml
docker build -t seekerr .
```

The web page is in [web](web) and uses SolidJS. It also needs Node, with the version of
[web/.node-version](web/.node-version). `go build` works without it, and then has no page.

```sh
cd web && npm ci && npm run build   # creates internal/web/dist
npm test                            # tries the page in Chrome, with fake services
cd .. && go build -tags web .       # seekerr with the page
```

To work on the page with fake services, run
`SEEKERR_DEMO=127.0.0.1:8484 go test -tags web -run TestDemo -timeout 0 ./internal/cli`, and `npm run dev` in `web`.

Configuration files in `config/` are ignored by git, except for the sample, because they have keys.

## Credits and license

Seekerr is [MIT licensed](LICENSE), except for the [guessit](guessit) folder.

- [GuessIt](https://github.com/guessit-io/guessit) by Rémi Alvergnat, Nicolas Wack and contributors: the `guessit`
  package, which reads release names, is an adaptation of it. That folder has the same license, the
  [LGPL v3 or later](guessit/LICENSE).
- [traktarr](https://github.com/l3uddz/traktarr/), the inspiration for Seekerr.
- The logo uses icons by **phatplus** and **freepik** from [www.flaticon.com](https://www.flaticon.com/).
