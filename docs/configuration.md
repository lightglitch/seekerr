# Configuration

The configuration is one YAML file, `config/seekerr.yaml`. `seekerr init` creates it, and you can change it in an editor
or in the [web interface](web-interface.md). [The sample](../config/seekerr.sample.yaml) has every setting with an explanation.

| Section | What it has |
| --- | --- |
| `cron` | [When to import](#schedule) |
| `web` | The [web interface](web-interface.md) |
| `logger` | How much to log, and in which file |
| `services` | Radarr, Sonarr and the [data services](#keys), with their keys |
| `notifications` | [Where to send messages](notifications.md) |
| `importer` | The [lists](lists.md) and [filters](filters.md) |

After a change, run `seekerr check`. It finds mistakes and tests your keys, services and lists.

A change in an editor needs a restart of `seekerr cron`. A change in the web interface does not.

## Keys

| Service | Needed for | Where to get the key |
| --- | --- | --- |
| Radarr, Sonarr | Adding movies and series. One of them is needed | In Radarr or Sonarr, under Settings, General |
| `mdblist` | The ratings. It or `omdb` is needed, see [where the ratings come from](filters.md#where-the-ratings-come-from). Lists of MDBList do not need it | [MDBList preferences](https://mdblist.com/preferences/#api), free for 1000 calls a day |
| `omdb` | The backup for the ratings | [omdbapi.com](https://www.omdbapi.com/apikey.aspx), free for 1000 calls a day |
| `tmdb` | Lists of type `tmdb` | [TMDB settings](https://www.themoviedb.org/settings/api), free |
| `trakt` | Lists of type `trakt` | The client ID of an [application](https://trakt.tv/oauth/applications) |

The file has your keys, so do not share it.

## Schedule

`cron` has the minute, hour, day of the month, month and day of the week:

| `cron` | When |
| --- | --- |
| `25 */2 * * *` | Every two hours, at 25 minutes past, the default |
| `30 6 * * *` | Every day at 6:30 |
| `0 20 * * 5` | Every Friday at 20:00 |

Choose a minute that is not 0. Many programs use the search of Sonarr exactly on the hour, and it often fails then.

With Docker, the `TZ` variable sets the time zone.

## Environment variables

Settings outside of filters and lists can come from the environment, which is useful for keys. Use capitals and `_`:
`services.radarr.apiKey` is `SEEKERR_SERVICES_RADARR_APIKEY`. `SEEKERR_CONFIG_PATH` is the folder of the configuration.

## Saved data

Seekerr keeps ratings, what it already told you and the last 100 imports in a database next to the configuration, such as
`seekerr.db`. So a restart does not repeat messages, or use up the daily limits of MDBList and OMDb. You can delete it.
