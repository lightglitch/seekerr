# Getting started

You need:

- [Radarr](https://radarr.video) for movies, [Sonarr 4](https://sonarr.tv) for series, or both
- A [free MDBList key](https://mdblist.com/preferences/#api), for the ratings. A [free OMDb key](https://www.omdbapi.com/apikey.aspx) is a good backup

## With Docker

Copy [docker-compose.yml](../docker-compose.yml) to an empty folder and run:

```sh
docker compose run --rm seekerr init               # asks a few questions and creates config/seekerr.yaml
docker compose run --rm seekerr check              # tests the keys, services and lists
docker compose run --rm seekerr import --dry-run   # shows what would be added
docker compose up -d                               # imports every two hours
```

On Linux, Docker creates the configuration as root: run `sudo chown $USER config/seekerr.yaml` to edit it.

You can also do this in the browser: set `SEEKERR_WEB_ENABLED` to `true` and publish port 8484 before the first start, and the
[web interface](web-interface.md) shows what is missing.

To run Seekerr as another user, set `PUID` and `PGID`. The files in `config` then belong to that user. For Unraid, see
[its own page](unraid.md).

## Without Docker

Download a [release](https://github.com/lightglitch/seekerr/releases) and run `seekerr init`, `seekerr check`,
`seekerr import --dry-run` and `seekerr cron`.

## What happens to new titles

Seekerr does not start a search until you turn on `searchForMovie` or `searchForMissing`. New titles are monitored
though, so Radarr and Sonarr can still download them when a release shows up. Set `monitored: false` for Radarr and
`monitor: none` for Sonarr to only fill the library.

## Commands

| Command | What it does |
| --- | --- |
| `seekerr init` | Creates a configuration file, with the profiles and folders of your Radarr and Sonarr |
| `seekerr check` | Tests everything without changing anything. `--notify` also sends a test message |
| `seekerr import` | Imports once. `--dry-run` only shows the result, `--list name` uses a single list |
| `seekerr cron` | Keeps running and imports on a schedule |
| `seekerr version` | Prints the version |

Use `--config file` for a configuration that is not in `config/seekerr.yaml`, and `--help` for all options.


## Next

1. Turn on the [web interface](web-interface.md) to see what the imports do.
2. Choose your [global filters](filters.md) and add [lists](lists.md).
3. Get [notifications](notifications.md).
