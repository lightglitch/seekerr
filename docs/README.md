# Documentation

Seekerr finds good movies and series for you, and adds them to Radarr and Sonarr. The goal is a library that grows by
itself, with titles that are worth watching, without looking through lists and ratings every week.

## How it works

1. **It reads your lists**: popular titles, new releases, a watchlist or a feed, from sites such as MDBList, TMDB, Trakt,
   Letterboxd and AniList.
2. **It gets the ratings** of each title, from sites such as IMDb, Rotten Tomatoes, Metacritic and Trakt.
3. **It drops what does not pass your filters**, such as an IMDb rating below 7, few votes, or a genre that you do not like.
4. **It adds the rest** to Radarr (movies) and Sonarr (series), and can send you a message.

It does this on a schedule. The history shows what was added, and why the rest was not. When Seekerr
cannot get the ratings of a title, it does not add it.

Seekerr does not download anything: Radarr and Sonarr do that, with your settings. It is also not a place where other people
ask for titles, as [Seerr](https://github.com/seerr-team/seerr) is.

## Pages

| Page | What it explains |
| --- | --- |
| [Getting started](getting-started.md) | Install Seekerr, and the commands |
| [Unraid](unraid.md) | Install it on Unraid, and set it up in the browser |
| [Web interface](web-interface.md) | Every page: status, history and settings |
| [Global filters](filters.md) | Ratings, genres, rules and near misses |
| [Lists](lists.md) | The sites that Seekerr can read |
| [Configuration](configuration.md) | The file, keys, schedule, environment variables and saved data |
| [Notifications](notifications.md) | Discord, Gotify, Slack and Telegram |
| [Add a sign-in](sign-in.md) | Put the web interface behind a sign-in, with an example |
| [Upgrading from version 1](migrating-to-v2.md) | What changed |

To build or change Seekerr, see [Development](../README.md#development).
