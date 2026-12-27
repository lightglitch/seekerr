# seekerr

Adds good movies to Radarr and good series to Sonarr, from lists on the internet.

[![GitHub issues](https://img.shields.io/github/issues/lightglitch/seekerr.svg?maxAge=60&style=flat-square)](https://github.com/lightglitch/seekerr/issues)
[![GitHub pull requests](https://img.shields.io/github/issues-pr/lightglitch/seekerr.svg?maxAge=60&style=flat-square)](https://github.com/lightglitch/seekerr/pulls)
[![MIT](https://img.shields.io/badge/license-MIT-blue.svg?maxAge=60&style=flat-square)](LICENSE)
[![Github Releases](https://img.shields.io/github/downloads/lightglitch/seekerr/total.svg?maxAge=60&style=flat-square)](https://github.com/lightglitch/seekerr/releases/)

Seekerr reads your lists, gets the ratings of each title from MDBList or OMDb, drops the ones that do not pass your
filters and adds the rest. It can tell you about it on Discord, Gotify, Slack or Telegram.

![The status page, with sample data](docs/images/status.png)

## Documentation

- [Getting started](docs/getting-started.md), with all commands
- [Unraid](docs/unraid.md)
- [Web interface](docs/web-interface.md), and how to [add a sign-in](docs/sign-in.md)
- [Global filters](docs/filters.md) and [lists](docs/lists.md)
- [Configuration](docs/configuration.md): keys, schedule and environment variables
- [Notifications](docs/notifications.md)
- [Upgrading from version 1](docs/migrating-to-v2.md)

## Quick start

You need [Radarr](https://radarr.video), [Sonarr 4](https://sonarr.tv) or both, and a
[free MDBList key](https://mdblist.com/preferences/#api).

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

## Configuration

[config/seekerr.sample.yaml](config/seekerr.sample.yaml) has every setting with an explanation. This is enough to start:

```yaml
services:
  radarr:
    url: "http://192.168.1.100:7878"
    apiKey: "your-key"
    quality: "HD-1080p"
  mdblist:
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

Keys can also come from environment variables: `services.radarr.apiKey` is `SEEKERR_SERVICES_RADARR_APIKEY`.

To see and change everything in the browser, turn on the [web interface](docs/web-interface.md). It has no sign-in, so only use it in
a network that you trust, or [add one](docs/sign-in.md).

## Development

You need Go. The version is in [go.mod](go.mod), and Go downloads it by itself.

```sh
go build .       # creates seekerr
go test ./...    # uses fake services, so it needs no keys
go run . check   # uses config/seekerr.yaml
docker build -t seekerr .
```

The web interface is in [web](web) and uses SolidJS. It also needs Node, with the version of
[web/.node-version](web/.node-version). `go build` works without it, and then has no page.

```sh
cd web && npm ci && npm run build   # creates internal/web/dist
npm test                            # tries the page in Chrome, with fake services
cd .. && go build -tags web .       # seekerr with the page
```

To work on the page with fake services, run
`SEEKERR_DEMO=127.0.0.1:8484 go test -tags web -run TestDemo -timeout 0 ./internal/cli`, and `npm run dev` in `web`.

The page is in English, French and Portuguese. The texts are in [web/src/locales](web/src/locales), and the documentation in
[docs/fr](docs/fr) and [docs/pt](docs/pt). Corrections and other languages are welcome.

Configuration files in `config/` are ignored by git, except for the sample, because they have keys.

## Credits and license

Seekerr is [MIT licensed](LICENSE), except for the [guessit](guessit) folder.

- [GuessIt](https://github.com/guessit-io/guessit) by Rémi Alvergnat, Nicolas Wack and contributors: the `guessit`
  package, which reads release names, is an adaptation of it. That folder has the same license, the
  [LGPL v3 or later](guessit/LICENSE).
- [traktarr](https://github.com/l3uddz/traktarr/), the inspiration for Seekerr.
- The logo uses icons by **phatplus** and **freepik** from [www.flaticon.com](https://www.flaticon.com/).
