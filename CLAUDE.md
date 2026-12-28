# CLAUDE.md

Guidance for Claude Code when working in this repository.

## Goal

Seekerr is a small Go command line tool and daemon. It reads movie and series lists, gets ratings from MDBList, drops what
does not pass the user's filters, adds the rest to Radarr (movies) and Sonarr (series), and notifies through Discord,
Gotify, Slack or Telegram. Users host it themselves, mostly on Docker: favour easy setup, readable errors and safe defaults.

This is a personal open source project. Company release processes do not apply: no release announcements, no Slack
posts, no "Release Notifications" section in the README. (`internal/notify` is a feature for end users.)

## Commands

```sh
go build .
go vet ./... && go test ./... && golangci-lint run ./...
go test -v -run TestReference ./guessit   # lists every difference from the original GuessIt
npm --prefix web ci && npm --prefix web run build && go build -tags web .   # with the web page
go run . check | init | import --dry-run | cron | version
```

## Never do this without being asked

- **Do not run `import` (without `--dry-run`) or `cron` with a real configuration.** They change a live Radarr and
  Sonarr and send notifications. Tests use fake servers, see `internal/cli/cli_test.go`.
- **Do not print or commit configuration files** other than `config/seekerr.sample.yaml`. They have real keys. Stage
  files by name, never `git add -A`.
- **Do not push to `master` or push `v*.*.*` tags.** They publish Docker images (`edge` for `master`, `latest` and `stable` for tags) and releases.

## Layout

| Path | Role |
| --- | --- |
| `internal/cli` | Commands, and `newApp`, which connects all the parts |
| `internal/config` | Reads, upgrades and checks the configuration |
| `internal/lists` | List sites, one file each, behind the `source` interface |
| `internal/filter` | Simple filters and Expr rules |
| `internal/mdblist`, `internal/omdb` | Ratings, with a cache. OMDb is the backup, see `internal/importer/ratings.go`. One of them is enough |
| `internal/anilist` | Anime: lists, scores and the IDs that connect them to TheTVDB |
| `internal/arr` | Radarr and Sonarr, on a shared client |
| `internal/importer` | Decides what to do with each item |
| `internal/notify` | Messages. Each service is a function in `formats.go` |
| `internal/cache`, `internal/store` | Answers that are kept for a day, and the SQLite database with them and the history |
| `internal/daemon` | The schedule. Only its goroutine may use the importer, which is not safe for others |
| `internal/web` | The API and page of `cron`. `internal/cli/web.go` connects it |
| `web` | The page: SolidJS 2, with the forms of the settings in `src/components/settings`, and solid-ui components in `src/components/ui`. Solid 2 differs a lot from 1, read `web/node_modules/solid-js/CHEATSHEET.md` first |
| `internal/httpx` | The only place that makes HTTP calls |
| `internal/media` | Shared types |
| `unraid` | The template and icon for Unraid. `docker-entrypoint.sh` is the `seekerr` command in Docker, for `PUID` and `PGID` |
| `guessit` | Reads release names. **LGPL**, see below |

To add a list site, write a `source` in `internal/lists`, register it in `NewReader`, and add it to `TestSources`, the
table in `docs/lists.md` and the sample configuration.

## Things to know

- Field names of `media.Item` are used in the filter rules of users. Renaming one breaks their configuration.
- `internal/config/testdata/v1.yaml` is a version 1 file that must keep working.
- A new setting needs an entry in `defaults` in `internal/config`, or its environment variable is ignored.
- The page has no sign-in: the API must never answer with keys, webhooks or addresses of lists. `TestWebHidesSecrets` checks it.
- `webApp.Test` tries settings that are not saved. It goes through `Edit`, which asks for the key again when the address changes. Without that, anybody could send the saved key to their own server.
- `media.Item.About` (poster and synopsis) is only to show, and rules cannot use it. The page can only load pictures from the servers in `posters` in `internal/web`.
- The headers `Remote-*` only give the name to show in the page. Anybody can send them, so they must never allow anything.
- The colours of the page are in `web/src/app.css`. A new theme is a hue there and a name in `web/src/theme.ts`. The browser tests check the contrast.
- `web/src/rules.ts` has the names that the rules editor suggests. A new field of `media.Item` goes there too, and a Go test checks it.
- The code of the page has the English texts, inside `t("…")` of `web/src/i18n.tsx`. The translations are in `web/src/locales`, and the
  build fails when one is missing. For a new language, add a file there, its name in `i18n.tsx`, its import in
  `web/src/pages/docs-pages.ts`, and a folder in `docs`.
- The API, the log and the notifications are in English. `web/src/server.ts` translates the messages people see most. When you
  change one of them in Go, change it there too. A browser test compares them.
- `internal/config/upgrade.go` gives old settings in the file their new names. When `upgrade` in `config.go` learns a new one, add it there too.
- `internal/config/edit.go` changes single settings in the YAML file. `web` and `logger` must stay out of it: they decide who can open the page and which files are written.
- Try the page only with `TestDemo`, which has fake services. Its buttons start real imports otherwise.
- When in doubt, do not add: an invalid rule, a missing rating because of an error, or a library that does not load
  must never end in an addition.
- Errors must not contain query strings or webhook addresses. `httpx` takes care of it.
- `guessit` is an adaptation of [GuessIt](https://github.com/guessit-io/guessit) under the LGPL v3 or later. Keep its
  license, credits and SPDX headers, and do not copy its code to other packages, which are MIT.

## Conventions

- The documentation for users is in `docs`, in Markdown. `web/docs.ts` makes pages of it for the web page, with the menu from the table in `docs/README.md`. When a page or setting changes, change it there too, also in `docs/pt` (European Portuguese) and `docs/fr`. They use the names of buttons from `web/src/locales`. A page without a translation is shown in English. Its pictures come from sample data, never from a real configuration.
- Before a tag, `CHANGELOG.md` needs a part with that version and its link at the end. `scripts/release-notes.sh` puts it on
  the page of the release, and the release stops without it.
- Conventional Commits: summary on the first line, details below. No co-author trailers.
- Everything in English, except the translations. New behaviour and fixes need a test. Add user-facing changes to `CHANGELOG.md`.
