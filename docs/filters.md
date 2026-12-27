# Global filters

Filters decide which titles of your lists are good enough. You can edit them in the [web interface](web-interface.md#global-filters), or in
the configuration file:

```yaml
importer:
  filter:
    minImdb: 7
    minVotes: 1000
  seriesFilter:
    minImdb: 7.5
```

## Settings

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

## Rules

`exclude` has rules in the [Expr language](https://expr-lang.org/docs/language-definition) for everything else:

```yaml
exclude:
  - 'Year > Now().Year()'
  - '"Horror" in Genre && Ratings.Imdb < 8'
```

Rules can use `Type`, `Title`, `OtherTitle` (a translation in brackets, only from feeds and AniList), `Year`, `Genre`, `Language`, `Runtime`, `ImdbVotes`, `CountRatings`, `Ratings.Imdb`,
`Ratings.Metacritic`, `Ratings.RottenTomatoes`, `Ratings.Trakt`, `Ratings.Letterboxd`, `Ratings.Anilist`, `UserRating`, `Imdb`, `Tmdb`, `Tvdb` and, for series, `Seasons`,
`Status` and `Network`. `Ratings.Sites()` is the number of sites with a score. A rating that does
not exist is 0.

### Examples

A title is rejected when the rule is true. The editor in the web interface has the same ones, under **Examples**.

```expr
// Not released yet
Year > Now().Year()

// Horror with a low rating
"Horror" in Genre && Ratings.Imdb < 8

// Without scores of critics
Ratings.Metacritic == 0 && Ratings.RottenTomatoes == 0

// Few votes, unless other sites like it
ImdbVotes < 2000 && !(Ratings.Letterboxd >= 3.8 && Ratings.Trakt >= 65)

// Movies longer than 3 hours
Type == "movie" && Runtime > 180

// Not in English
!("English" in Language)

// Old series with many seasons
Type == "series" && Status == "ended" && Seasons > 10
```

## Near misses

With `importer.nearMisses: true`, Seekerr tells you about items that were almost added, so you can decide yourself. These
pass every filter but one score, which is at most 10% too low: "Trakt 67 is below 70". `import --dry-run` always shows
them. In the web interface, **Add** in the [history](web-interface.md#history) adds one of them after all. This only works for the simple score filters, not for `exclude` rules.

## Where the ratings come from

| | MDBList | OMDb |
| --- | --- | --- |
| Scores | IMDb, Rotten Tomatoes, Metacritic, Trakt, Letterboxd | IMDb, Rotten Tomatoes, Metacritic |
| `Language` in rules | The original language | All languages |

One key is enough, and [MDBList](https://mdblist.com/preferences/#api) is the better one. With both, Seekerr asks MDBList, and
[OMDb](https://www.omdbapi.com/apikey.aspx) only when MDBList:

- does not know the title, or does not have its IMDb score, genres or language
- refuses, such as when its daily limit is reached

OMDb does not have Trakt and Letterboxd. So when MDBList refuses and your filter uses them, or `minScores`, the titles wait for
the next import. They also wait when OMDb refuses. The page and the `PROBLEMS` notification tell you.
An unknown score never adds a title by mistake.

Free keys of both services allow 1,000 calls a day. Seekerr keeps each answer for a day, and asks MDBList for up to 50 titles
with one call. MDBList also refuses many calls in a short time. Seekerr then stops asking it for a minute or more.

Almost every movie has a score on Trakt and Letterboxd, so use a higher `minScores` with MDBList.

## AniList

AniList has an entry for each season of an anime. Seekerr finds the right series with the IDs of
[Fribb/anime-lists](https://github.com/Fribb/anime-lists) (ODbL), which it downloads once a day. An item of an AniList
list has the score of that season, and other items the one of the first season.

These scores are only read when a filter uses them. AniList allows 30 calls per minute, so a first import with many anime
takes some minutes. They do not count for `minScores`.
